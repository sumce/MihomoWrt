<script setup lang="ts">
import { ChevronRight, Network } from "@lucide/vue";
import type { Instance } from "../../api/client";
import SourceTag from "../../shared/SourceTag.vue";
defineProps<{ instance: Instance; selected: string; disabled: boolean }>();
const emit = defineEmits<{ select: [id: string] }>();
</script>
<template>
  <section class="card summary">
    <div class="bar">
      <h2>
        接口状态 <span class="counter">{{ instance.tunnels.length }}</span>
      </h2>
      <span class="muted"
        >目标 v{{ instance.desired }} · 模拟生效 v{{ instance.applied }} · 重载
        {{ instance.reloads }} 次</span
      >
    </div>
    <div class="scroll">
      <table>
        <thead>
          <tr>
            <th>接口 / 设备</th>
            <th>IPv4 地址</th>
            <th>出站策略</th>
            <th>当前选择</th>
            <th>模拟状态</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="t in instance.tunnels"
            :key="t.id"
            :class="{ selected: selected === t.id }"
            @click="!disabled && emit('select', t.id)"
          >
            <td>
              <button
                class="row"
                :aria-pressed="selected === t.id"
                :disabled="disabled"
              >
                <Network :size="16" />{{ t.logical }}</button
              ><code>{{ t.device }}</code>
            </td>
            <td>
              <code>{{ t.addresses[0] }}</code>
              <small v-if="t.addresses.length > 1"
                >+{{ t.addresses.length - 1 }}</small
              >
            </td>
            <td>{{ t.mode === "fixed" ? "固定节点" : "动态筛选" }}</td>
            <td>
              <template v-if="t.mode === 'fixed'"
                ><SourceTag :source="t.nodeSource" />{{ t.nodeLabel }}</template
              ><template v-else
                >{{ t.filter }} · {{ t.candidates.length }} 个候选</template
              >
            </td>
            <td>
              <span
                class="status"
                :class="{
                  stopped:
                    t.plannedReject || instance.applied !== instance.desired,
                }"
                ><i></i
                >{{
                  t.locked
                    ? "已停用 · 等待手动选择"
                    : instance.applied !== instance.desired
                      ? "待重新应用"
                      : t.plannedReject
                        ? "已拒绝 · 无候选"
                        : "模拟已应用"
                }}</span
              >
            </td>
            <td><ChevronRight :size="16" /></td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>
