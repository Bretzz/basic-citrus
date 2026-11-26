<script setup lang="ts">
const props = defineProps({
  name: { type: String, required: true },
  size: { type: Number, default: 0 },
  link: { type: String, required: true },
})

const formatBytes = (bytes: number) => {
  if (!bytes || bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return `${(bytes / Math.pow(k, i)).toFixed(1)} ${sizes[i]}`
}

const getExtension = (filename: string) => {
  const parts = filename.split('.')
  return parts.length > 1 ? parts.pop()?.toLowerCase() : ''
}

const downloadFile = () => {
  if (props.link) {
    window.location.href = props.link
  }
}
</script>

<template>
  <div
    @click="downloadFile"
    class="grid grid-cols-12 gap-2 px-4 py-3 items-center hover:bg-zinc-900/50 transition-colors cursor-pointer group text-xs"
  >
    <!-- File Name & Extension Icon -->
    <div class="col-span-7 flex items-center gap-2.5 truncate">
      <div class="w-6 h-6 rounded bg-zinc-900 border border-zinc-800 flex items-center justify-center text-[#ACD3E3]">
        <!-- Image icon -->
        <svg v-if="['png', 'jpg', 'jpeg', 'svg', 'gif', 'webp'].includes(getExtension(props.name) || '')" class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16l4.586-4.586a2 2 0 012.828 0L16 16m-2-2l1.586-1.586a2 2 0 012.828 0L20 14m-6-6h.01M6 20h12a2 2 0 002-2V6a2 2 0 00-2-2H6a2 2 0 00-2 2v12a2 2 0 002 2z" />
        </svg>
        <!-- Code / Text icon -->
        <svg v-else-if="['js', 'ts', 'vue', 'json', 'html', 'css', 'py', 'go', 'rs'].includes(getExtension(props.name) || '')" class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 20l4-16m4 4l4 4-4 4M6 16l-4-4 4-4" />
        </svg>
        <!-- Default file icon -->
        <svg v-else class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 21h10a2 2 0 002-2V9.414a1 1 0 00-.293-.707l-5.414-5.414A1 1 0 0012.586 3H7a2 2 0 00-2 2v14a2 2 0 002 2z" />
        </svg>
      </div>

      <span class="truncate text-[#ACD3E3] font-medium group-hover:text-[#D3E3AC] transition-colors">
        {{ props.name }}
      </span>
    </div>

    <!-- Size -->
    <div class="col-span-3 text-[#E3ACD3]">
      {{ formatBytes(props.size) }}
    </div>

    <!-- Download Icon Action -->
    <div class="col-span-2 text-right">
      <a
        :href="props.link"
        @click.stop
        :title="`Download ${props.name}`"
        aria-label="Download file"
        class="inline-flex items-center justify-center p-1.5 rounded bg-zinc-900 border border-zinc-800 text-zinc-400 hover:border-[#ACD3E3]/50 hover:text-[#ACD3E3] transition-colors"
      >
        <svg class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-4l-4 4m0 0l-4-4m4 4V4" />
        </svg>
      </a>
    </div>
  </div>
</template>