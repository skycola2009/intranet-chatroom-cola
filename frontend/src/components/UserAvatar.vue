<template>
  <div class="user-avatar" :style="style">
    <img v-if="showImg" :src="props.src" alt="" @error="failed = true" />
    <span v-else>{{ initial }}</span>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'

const props = defineProps<{ src?: string; name?: string; size?: number }>()
const failed = ref(false)
const size = computed(() => props.size ?? 36)
const showImg = computed(() => !!props.src && !failed.value)
const initial = computed(() => (props.name || '?').slice(0, 1).toUpperCase())
const style = computed(() => ({
  width: size.value + 'px',
  height: size.value + 'px',
  fontSize: Math.round(size.value * 0.42) + 'px'
}))

watch(
  () => props.src,
  () => {
    failed.value = false
  }
)
</script>

<style scoped>
.user-avatar {
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  background: rgba(255, 192, 0, 0.1);
  border: 1px solid rgba(255, 192, 0, 0.3);
  color: var(--gold);
  font-weight: 600;
  overflow: hidden;
  flex-shrink: 0;
}
.user-avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
</style>
