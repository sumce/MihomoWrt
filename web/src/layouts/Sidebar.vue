<script setup lang="ts">
import { ref, onMounted, onUnmounted } from "vue";
import { Network, Database, GitPullRequest, Boxes } from "@lucide/vue";
defineProps<{ online: boolean }>();
const items = [
  { name: "TUN 接口", id: "interfaces", icon: Network },
  { name: "订阅与节点", id: "pool", icon: Database },
  { name: "变更计划", id: "plan", icon: GitPullRequest },
];
const active = ref(location.hash.slice(1) || "interfaces");
function update() {
  active.value = location.hash.slice(1) || "interfaces";
}
onMounted(() => window.addEventListener("hashchange", update));
onUnmounted(() => window.removeEventListener("hashchange", update));
</script>
<template>
  <aside>
    <div class="brand">
      <span><Boxes :size="24" /></span>MihomoWrt
    </div>
    <nav>
      <small>工作区</small>
      <a
        v-for="item in items"
        :key="item.id"
        :class="{ active: active === item.id }"
        :href="'#' + item.id"
      >
        <component :is="item.icon" :size="18" />{{ item.name }}</a
      >
    </nav>
    <div class="local">
      <span
        ><i :class="{ on: online }"></i>
        {{ online ? "已读取本地 API" : "等待本地 API" }}</span
      ><code>DEMO · API v1</code>
    </div>
  </aside>
</template>
