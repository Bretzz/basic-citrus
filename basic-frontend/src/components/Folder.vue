<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'

const props = defineProps({
  name: { type: String, required: true },
  link: { type: String, default: '' },
})

const route = useRoute()
const router = useRouter()

const targetSubPath = computed(() => {
  const rawParam = route.params.path
  const currentSegments = Array.isArray(rawParam)
    ? rawParam.filter(Boolean)
    : rawParam
      ? String(rawParam).split('/').filter(Boolean)
      : []

  return [...currentSegments, props.name!].join('/')
})

const openFolder = () => {
  router.push(`/folder/${targetSubPath.value}`)
}
</script>

<template>
  <div
    @click="openFolder"
    class="flex items-center gap-3 p-3 rounded-md bg-zinc-900/80 border border-zinc-800 hover:border-[#D3E3AC]/60 hover:bg-zinc-900 transition-all cursor-pointer group select-none"
  >
    <!-- Generic folder icon -->
    <div class="w-8 h-8 rounded bg-[#D3E3AC]/10 border border-[#D3E3AC]/30 flex items-center justify-center text-[#D3E3AC] group-hover:scale-105 transition-transform">
      <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 7v10a2 2 0 002 2h14a2 2 0 002-2V9a2 2 0 00-2-2h-6l-2-2H5a2 2 0 00-2 2z" />
      </svg>
    </div>

    <div class="truncate text-xs font-medium text-[#ACD3E3] group-hover:text-[#D3E3AC] transition-colors">
      {{ props.name }}
    </div>
  </div>
</template>