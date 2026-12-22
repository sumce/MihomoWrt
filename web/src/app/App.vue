<script setup lang="ts">
import { computed, onMounted, ref, shallowRef } from "vue";
import {
  RefreshCw,
  FlaskConical,
  Server,
  TriangleAlert,
  CircleCheck,
} from "@lucide/vue";
import {
  ApiError,
  getState,
  syncSample,
  editTunnel,
  type State,
  type Edit,
  type Variant,
} from "../api/client";
import Sidebar from "../layouts/Sidebar.vue";
import TunnelTable from "../features/interfaces/TunnelTable.vue";
import TunnelEditor from "../features/interfaces/TunnelEditor.vue";
import SamplePanel from "../features/interfaces/SamplePanel.vue";

const state = shallowRef<State>();
const instanceId = ref("");
const tunnelId = ref("");
const busy = ref(false);
const message = ref("");
const error = ref("");
const generation = ref(0);
const current = computed(
  () =>
    state.value?.instances.find((i) => i.id === instanceId.value) ??
    state.value?.instances[0],
);
const tunnel = computed(
  () =>
    current.value?.tunnels.find((t) => t.id === tunnelId.value) ??
    current.value?.tunnels[0],
);
const nodes = computed(
  () => state.value?.sources.flatMap((s) => s.nodes) ?? [],
);
function selectInstance(e: Event) {
  instanceId.value = (e.target as HTMLSelectElement).value;
  tunnelId.value = "";
  clearNotice();
}
function clearNotice() {
  error.value = "";
  message.value = "";
}
async function perform(operation: () => Promise<State>, success: string) {
  if (busy.value) return;
  busy.value = true;
  clearNotice();
  try {
    state.value = await operation();
    generation.value++;
    message.value = success;
  } catch (e) {
    error.value =
      e instanceof ApiError
        ? e.message
        : "本地管理服务暂时不可用，请刷新重试。";
    // Never retry a write after an uncertain outcome. Re-read visible status.
    if (
      e instanceof ApiError &&
      ["STALE", "SOURCE", "APPLY", "STORAGE"].includes(e.problem.code)
    ) {
      try {
        state.value = await getState();
      } catch {
        error.value += " 状态回读失败。";
      }
    }
  } finally {
    busy.value = false;
  }
}
function save(edit: Edit) {
  const instance = current.value,
    item = tunnel.value;
  if (instance && item)
    void perform(
      () => editTunnel(instance.id, item.id, edit),
      "已保存并通过模拟验证",
    );
}
function refresh() {
  void perform(getState, "");
}
function sync(variant: Variant) {
  void perform(() => syncSample(variant), "样本已同步，请查看本次变更计划");
}
onMounted(refresh);
</script>
<template>
  <Sidebar :online="!!state" />
  <main>
    <header class="top">
      <div class="crumb">实例管理 <span>/</span> <b>TUN 接口</b></div>
      <div class="tools">
        <label class="instance"
          ><Server :size="16" /><select
            aria-label="当前实例"
            :value="current?.id"
            :disabled="busy"
            @change="selectInstance"
          >
            <option
              v-for="item in state?.instances"
              :key="item.id"
              :value="item.id"
            >
              {{ item.name }} · {{ item.id }}
            </option>
          </select></label
        >
        <button
          class="icon"
          type="button"
          title="重新读取状态"
          aria-label="重新读取状态"
          :disabled="busy"
          @click="refresh"
        >
          <RefreshCw :size="16" />
        </button>
      </div>
    </header>
    <div class="content">
      <div class="heading" id="interfaces">
        <h1>TUN 接口</h1>
        <span class="notice"
          ><FlaskConical :size="15" />模拟数据 · 未连接真实路由器</span
        >
      </div>
      <div v-if="error || state?.unsaved" class="alert bad" role="alert">
        <TriangleAlert :size="17" />{{
          error || "本地状态未落盘，请重试同步。"
        }}
      </div>
      <div v-else-if="message" class="alert good" role="status">
        <CircleCheck :size="17" />{{ message }}
      </div>
      <template v-if="current && tunnel && state">
        <TunnelTable
          :instance="current"
          :selected="tunnel.id"
          :disabled="busy"
          @select="
            tunnelId = $event;
            clearNotice();
          "
        />
        <div class="grid">
          <TunnelEditor
            :key="[current.id, tunnel.id, state.revision, generation].join(':')"
            :tunnel="tunnel"
            :nodes="nodes"
            :revision="state.revision"
            :disabled="busy || state.unsaved"
            :siblings="current.tunnels.map((t) => t.logical)"
            @save="save"
          />
          <SamplePanel :state="state" :disabled="busy" @sync="sync" />
        </div>
        <p class="footnote">
          实际转发未验证 · OpenWrt 备用路径未验证 · 未修改 WAN、系统 DNS
          或防火墙
        </p>
      </template>
      <p v-else-if="busy" role="status">正在读取本地管理服务…</p>
    </div>
  </main>
</template>
