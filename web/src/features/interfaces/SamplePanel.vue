<script setup lang="ts">
import { ref } from "vue";
import { Database, RefreshCw, GitPullRequest } from "@lucide/vue";
import type { State, Variant } from "../../api/client";
import SourceTag from "../../shared/SourceTag.vue";
defineProps<{ state: State; disabled: boolean }>();
const emit = defineEmits<{ sync: [variant: Variant] }>();
const variant = ref<Variant>("removed");
const reasons = {
  missing: "固定节点已移除",
  empty: "动态候选为空",
  manual: "手动修改",
  snapshot: "有效候选或参数变化",
};
const actions = {
  reject: "拒绝转发",
  reload: "模拟重载",
  restore: "手动恢复",
  failed: "模拟失败",
};
</script>
<template>
  <div class="stack">
    <section id="pool" class="card">
      <div class="bar">
        <h2><Database :size="17" />订阅与节点</h2>
        <span class="muted">全局共享</span>
      </div>
      <div class="body">
        <details v-for="source in state.sources" :key="source.id">
          <summary>
            <span><SourceTag :source="source.id" />订阅 {{ source.id }}</span>
            <span class="muted"
              >{{ source.nodes.length }} 个节点 · v{{ source.version }}</span
            >
            <span class="sync" :class="{ fail: source.failed }">{{
              source.failed ? "同步失败" : "已同步"
            }}</span>
          </summary>
          <small
            >上次成功
            {{
              source.lastSuccess
                ? new Date(source.lastSuccess).toLocaleString()
                : "本地快照"
            }}</small
          >
          <div class="nodes">
            <span v-for="n in source.nodes" :key="n.id"
              >{{ n.name }} <code>{{ n.id.slice(-6) }}</code></span
            >
          </div>
        </details>
        <label for="sample">替换订阅 A 的本地样本</label>
        <div class="line">
          <select id="sample" v-model="variant" :disabled="disabled">
            <option value="removed">移除「香港 01」</option>
            <option value="base">恢复原始样本</option>
            <option value="added">新增「东京 03」</option>
            <option value="broken">损坏的样本</option>
          </select>
          <button
            class="sync-button"
            :disabled="disabled"
            @click="emit('sync', variant)"
          >
            <RefreshCw :size="14" />替换并同步
          </button>
        </div>
      </div>
    </section>
    <section id="plan" class="card">
      <div class="bar">
        <h2><GitPullRequest :size="17" />变更计划</h2>
        <code>rev {{ state.revision }}</code>
      </div>
      <div class="body">
        <p v-if="!state.changes.length" class="muted">
          当前没有需要重载的接口。
        </p>
        <div v-for="item in state.changes" :key="item.tunnel" class="impact">
          <b>{{ item.instance }} / {{ item.tunnel }}</b>
          <span>{{ reasons[item.reason] }} · {{ actions[item.action] }}</span>
        </div>
        <div v-for="i in state.instances" :key="i.id" class="line stats">
          <span>{{ i.name }}</span><span
            >目标 v{{ i.desired }} · 模拟 v{{ i.applied }} · 重载
            {{ i.reloads }} 次</span
          >
        </div>
      </div>
    </section>
  </div>
</template>
