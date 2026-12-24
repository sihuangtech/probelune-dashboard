<script setup lang="ts">
import { computed } from 'vue'
import { usePolling, date, number } from '../lib/api'
import type { Monitor, Node, Overview } from '../lib/models'
import { t } from '../lib/i18n'
import HealthPill from '../components/HealthPill.vue'
import TideWater from '../components/TideWater.vue'
import { endpoint } from '../lib/endpoint'
import { checkTypeLabel } from '../features/checks/catalog'
const { data, error } = usePolling<Overview>(() => '/overview', {
  monitors: [],
  nodes: [],
  incidents: [],
  summary: {},
  online_nodes: 0,
  time: 0,
})
const targets = computed(() =>
  data.value.nodes.filter((node) => node.role !== 'panel' && !node.revoked),
)
const online = computed(() => targets.value.filter(isOnline).length)
const panel = computed(() =>
  data.value.nodes.find((node) => node.role === 'panel' && !node.revoked),
)
const active = computed(() => data.value.monitors.filter((m) => !m.archived))
function groupHealth(checks: Monitor[]) {
  const live = checks.filter((m) => m.enabled)
  if (!live.length) return checks.length ? 'paused' : 'noChecks'
  if (live.every((m) => m.status === 'down')) return 'down'
  if (live.some((m) => ['down', 'partial'].includes(m.status))) return 'mixedHealth'
  return live.every((m) => m.status === 'healthy' && m.coverage_complete) ? 'healthy' : 'unknown'
}
// Names are an association only when unique; executor IDs identify the source, not the target.
const servers = computed(() =>
  targets.value.map((node) => {
    const checks =
      targets.value.filter((n) => n.name === node.name).length === 1
        ? active.value.filter((m) => m.name === node.name)
        : []
    return { node, checks, status: groupHealth(checks) }
  }),
)
const remaining = computed(() => {
  const assigned = new Set(servers.value.flatMap((s) => s.checks.map((m) => m.id)))
  return active.value.filter((m) => !assigned.has(m.id))
})
function panelCheck(m: Monitor) {
  try {
    return m.check.type === 'http' && new URL(m.check.target).host === location.host
  } catch {
    return false
  }
}
// 面板自身的检测排在最前，其余目标保持原有顺序。
const rows = computed(() => [
  ...remaining.value.filter(panelCheck),
  ...remaining.value.filter((m) => !panelCheck(m)),
])
// 只列出实际参与检测的位置，单一面板执行时就是一列。
const locations = computed(() =>
  data.value.nodes.filter(
    (n) => !n.revoked && rows.value.some((m) => m.states.some((s) => s.node_id === n.id)),
  ),
)
const live = computed(() => active.value.filter((m) => m.enabled))
const healthy = computed(() => live.value.filter((m) => m.status === 'healthy').length)
const failing = computed(() => live.value.filter((m) => ['down', 'partial'].includes(m.status)))
const isOnline = (node: Node) => node.enabled && data.value.time - node.last_seen <= 60
const stateAt = (m: Monitor, node: Node) => m.states.find((s) => s.node_id === node.id)
const latencyAt = (m: Monitor, node: Node) => {
  const state = stateAt(m, node)
  return state?.status === 'healthy' && state.result?.latency_ms != null
    ? number(state.result.latency_ms, ' ms')
    : t(state?.status || 'unknown')
}
</script>

<template>
  <div class="page-title">
    <div>
      <h1>{{ t('overview') }}</h1>
      <p v-if="panel" class="muted">{{ t('probeSource') }}: {{ panel.name }}</p>
    </div>
  </div>
  <el-alert
    v-if="error"
    :title="t('offlineCache') + ' - ' + error"
    type="warning"
    :closable="false"
  />
  <section v-if="data.time" class="tide-panel">
    <TideWater :level="live.length ? 12 + (healthy / live.length) * 62 : 6" />
    <div class="tide-finding">
      <p v-if="!failing.length">{{ t('noIncident') }}</p>
      <router-link v-for="m in failing.slice(0, 3)" :key="m.id" :to="'/monitors/' + m.id"
        ><i :class="m.status" />{{ m.name }} <span>{{ t(m.status) }}</span></router-link
      >
      <router-link v-if="failing.length > 3" to="/monitors">+{{ failing.length - 3 }}</router-link>
    </div>
    <dl>
      <div>
        <dt>{{ t('healthy') }}</dt>
        <dd>
          {{ healthy }}<small> / {{ live.length }}</small>
        </dd>
      </div>
      <div>
        <dt>{{ t('failures') }}</dt>
        <dd>{{ failing.length }}</dd>
      </div>
      <div>
        <dt>{{ t('onlineNodes') }}</dt>
        <dd>
          {{ online }}<small> / {{ targets.length }}</small>
        </dd>
      </div>
    </dl>
  </section>

  <section v-if="rows.length" class="panel">
    <div class="section-title">
      <h2>{{ t(locations.length > 1 ? 'matrix' : 'otherTargets') }}</h2>
      <router-link to="/monitors">{{ t('monitors') }}</router-link>
    </div>
    <div class="matrix">
      <table>
        <thead>
          <tr>
            <th scope="col">{{ t('target') }}</th>
            <th v-for="node in locations" :key="node.id" scope="col">{{ node.name }}</th>
            <th scope="col" class="overall">{{ t('monitorStatus') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="m in rows" :key="m.id">
            <th scope="row">
              <router-link :to="'/monitors/' + m.id">{{ m.name }}</router-link
              ><small>{{ checkTypeLabel(m.check.type) }}, {{ endpoint(m.check) }}</small>
            </th>
            <td
              v-for="node in locations"
              :key="node.id"
              :data-label="node.name"
              :class="stateAt(m, node) ? stateAt(m, node)!.status : 'absent'"
            >
              <span v-if="stateAt(m, node)"><i />{{ latencyAt(m, node) }}</span>
            </td>
            <td class="overall">
              <HealthPill :status="m.maintenance ? 'maintenance' : m.status" />
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>

  <div class="overview-columns">
    <section class="panel">
      <div class="section-title">
        <h2>{{ t('serverHealth') }}</h2>
        <router-link to="/nodes">{{ t('view') }}</router-link>
      </div>
      <article v-for="s in servers" :key="s.node.id" class="server-row">
        <div>
          <strong>{{ s.node.name }}</strong>
          <small>{{ t('heartbeat') }} {{ date(s.node.last_seen) }}</small>
        </div>
        <HealthPill
          :status="s.checks.length ? s.status : isOnline(s.node) ? 'online' : 'offline'"
        />
        <div v-if="s.checks.length" class="check-links">
          <router-link
            v-for="m in s.checks"
            :key="m.id"
            :to="'/monitors/' + m.id"
            :title="endpoint(m.check)"
            ><i :class="m.status" />{{ checkTypeLabel(m.check.type) }}
            {{ t(m.status) }}</router-link
          >
        </div>
      </article>
      <el-empty v-if="data.time && !servers.length" :image-size="72" />
    </section>
    <section class="panel">
      <div class="section-title">
        <h2>{{ t('incidents') }}</h2>
        <router-link to="/incidents">{{ t('view') }}</router-link>
      </div>
      <p v-if="!data.incidents.length" class="muted">{{ t('noIncident') }}</p>
      <router-link
        v-for="incident in data.incidents"
        :key="incident.id"
        :to="'/incidents?id=' + incident.id"
        class="server-row"
      >
        <div>
          <strong>{{ incident.name }}</strong>
          <small>{{ date(incident.opened_at) }}</small>
        </div>
        <HealthPill :status="incident.node_id ? 'offline' : 'failed'" />
      </router-link>
    </section>
  </div>
</template>

<style scoped>
i {
  width: 9px;
  height: 9px;
  border-radius: 50%;
  flex: none;
  background: var(--state-unknown);
}
i.healthy,
.healthy i {
  background: var(--state-healthy);
}
i.down,
.failed i {
  background: var(--state-down);
}
i.partial,
.pending i {
  background: var(--state-partial);
}
.tide-panel {
  position: relative;
  overflow: hidden;
  min-height: 232px;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 32px;
  margin-bottom: 24px;
  padding: 28px 32px;
  border-radius: 16px;
  background: var(--tide-sky);
  color: #f1faf7;
}
.tide-finding,
.tide-panel dl {
  position: relative;
}
.tide-finding {
  display: grid;
  justify-items: start;
  gap: 6px;
  font-size: clamp(20px, 2.4vw, 28px);
  line-height: 1.35;
}
.tide-finding p {
  margin: 0;
}
.tide-finding a {
  color: inherit;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px 12px;
}
.tide-finding a span {
  color: #ffd9a0;
}
.tide-finding a:hover {
  text-decoration: underline;
  text-underline-offset: 5px;
}
.tide-panel dl {
  display: flex;
  flex-wrap: wrap;
  gap: 16px 56px;
  margin: 0;
}
.tide-panel dt {
  font-size: 14px;
}
.tide-panel dd {
  margin: 0;
  font-size: 40px;
  line-height: 1.1;
}
.tide-panel dd small {
  color: inherit;
  font-size: 20px;
}
.matrix table {
  width: 100%;
  border-collapse: collapse;
}
.matrix th,
.matrix td {
  padding: 14px 16px 14px 0;
  border-top: 1px solid var(--line);
  text-align: start;
  font-weight: 400;
}
.matrix thead th {
  border: 0;
  padding-top: 0;
  color: var(--muted);
  font-size: 13px;
}
.matrix tbody th {
  overflow-wrap: anywhere;
}
.matrix tbody th a {
  display: block;
  color: var(--ink);
  font-size: 16px;
  font-weight: 600;
}
.matrix tbody th a:hover {
  color: var(--teal);
}
.matrix td span {
  display: inline-flex;
  align-items: center;
  gap: 9px;
}
.matrix td.failed {
  color: var(--state-down-ink);
  font-weight: 600;
}
.matrix .overall {
  padding-inline-end: 0;
  text-align: end;
}
.overview-columns {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 24px;
  align-items: start;
}
.server-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px 16px;
  padding: 14px 0;
  border-top: 1px solid var(--line);
  color: var(--ink);
  overflow-wrap: anywhere;
}
.server-row small {
  display: block;
}
.section-title + .server-row {
  border-top: 0;
  padding-top: 0;
}
.check-links {
  width: 100%;
  display: flex;
  flex-wrap: wrap;
  gap: 8px 20px;
}
.check-links a {
  display: inline-flex;
  align-items: center;
  gap: 7px;
}
@media (max-width: 1100px) {
  .overview-columns {
    grid-template-columns: minmax(0, 1fr);
    gap: 0;
  }
}
@media (max-width: 700px) {
  .tide-panel {
    padding: 22px 20px;
    min-height: 210px;
  }
  .tide-panel dl {
    gap: 16px 32px;
  }
  .tide-panel dd {
    font-size: 32px;
  }
  .matrix thead {
    display: none;
  }
  .matrix tr {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    gap: 6px 12px;
    padding: 14px 0;
    border-top: 1px solid var(--line);
  }
  .matrix tbody tr:first-child {
    border: 0;
    padding-top: 0;
  }
  .matrix tbody th,
  .matrix td {
    border: 0;
    padding: 0;
  }
  .matrix .overall {
    grid-area: 1 / 2;
  }
  .matrix td:not(.overall) {
    grid-column: 1 / -1;
    display: flex;
    justify-content: space-between;
    gap: 12px;
  }
  .matrix td:not(.overall)::before {
    content: attr(data-label);
    color: var(--muted);
    font-weight: 400;
  }
  .matrix td.absent {
    display: none;
  }
}
</style>
