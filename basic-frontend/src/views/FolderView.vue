<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import Folder from '@/components/Folder.vue'
import File from '@/components/File.vue'

interface FileData {
  name: string
  size: number
}

interface FolderData {
  path: string
  subdirs: string[]
  files: FileData[]
  size: number
}

const route = useRoute()
const router = useRouter()
const folder = ref<FolderData | undefined>(undefined)
const loading = ref(true)
const error = ref('')

const URL = ''//'http://localhost:8080'

const pathSegments = computed(() => {
  const raw = route.params.path
  if (Array.isArray(raw)) return raw.filter(Boolean)
  if (typeof raw === 'string' && raw.length > 0) return raw.split('/').filter(Boolean)
  return []
})

const currentPath = computed(() => {
  return pathSegments.value.length > 0 ? `/${pathSegments.value.join('/')}` : '/'
})

const folderDownloadUrl = computed(() => {
  return `${URL}/download?item=${encodeURIComponent(currentPath.value)}`
})

const goUp = () => {
  if (pathSegments.value.length <= 1) {
    router.push('/folder')
  } else {
    router.push(`/folder/${pathSegments.value.slice(0, -1).join('/')}`)
  }
}

const buildItemPath = (itemName: string) => {
  return pathSegments.value.length > 0
    ? `/${[...pathSegments.value, itemName].join('/')}`
    : `/${itemName}`
}

const fetchFolderData = async (targetPath: string) => {
  loading.value = true
  error.value = ''
  try {
    const res = await fetch(`${URL}/view?folder=${encodeURIComponent(targetPath)}`)
    if (!res.ok) throw new Error('Folder not found')
    folder.value = await res.json()
  } catch (e: any) {
    error.value = e.message || 'Error loading folder'
  } finally {
    loading.value = false
  }
}

const formatBytes = (bytes: number) => {
  if (!bytes || bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return `${(bytes / Math.pow(k, i)).toFixed(1)} ${sizes[i]}`
}

onMounted(() => {
  fetchFolderData(currentPath.value)
})

watch(currentPath, (newPath) => {
  fetchFolderData(newPath)
})
</script>

<template>
  <div class="max-w-4xl mx-auto p-6 font-mono text-zinc-200 space-y-6">
    <!-- Header / Navbar -->
    <div class="flex items-center justify-between pb-4 border-b border-zinc-800 gap-4">
      <div class="flex items-center gap-2 min-w-0">
        <button
          v-if="pathSegments.length > 0"
          @click="goUp"
          class="text-xs text-zinc-500 hover:text-[#ACD3E3] transition-colors mr-1 shrink-0 cursor-pointer"
        >
          cd ../
        </button>
        <h1 class="text-xl font-bold text-[#D3E3AC] flex items-center gap-1 truncate">
          <span class="text-zinc-500 font-normal shrink-0">/view?folder=</span>
          <span class="truncate">{{ currentPath }}</span>
        </h1>
      </div>
      <span class="text-xs px-2.5 py-1 rounded border border-zinc-800 bg-zinc-900 text-[#ACD3E3] shrink-0">
        basic explorer v1.0
      </span>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="text-zinc-500 text-sm animate-pulse">
      &gt; reading folder structure...
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="text-red-400 bg-red-950/30 p-4 rounded-md border border-red-900/50 text-sm">
      [ERROR] {{ error }}
    </div>

    <!-- Finder Explorer Container -->
    <div v-else-if="folder" class="bg-zinc-950 border border-zinc-800 rounded-lg overflow-hidden shadow-2xl flex flex-col">
      <!-- Folder Info Bar + Current Folder Download -->
      <div class="bg-zinc-900/80 px-4 py-3 border-b border-zinc-800 text-xs text-zinc-400 flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-4 min-w-0">
          <span class="truncate">Path: <strong class="text-zinc-200">{{ folder.path }}</strong></span>
          <span class="shrink-0">Total Size: <strong class="text-[#E3ACD3]">{{ formatBytes(folder.size) }}</strong></span>
        </div>

        <a
          :href="folderDownloadUrl"
          title="Download current folder as .zip"
          aria-label="Download current folder"
          class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded bg-zinc-950 border border-zinc-800 text-[#D3E3AC] hover:border-[#D3E3AC]/60 hover:bg-zinc-900 transition-colors shrink-0"
        >
          <svg class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-4l-4 4m0 0l-4-4m4 4V4" />
          </svg>
          <span>Download Folder</span>
        </a>
      </div>

      <!-- Subdirectories Section (Top View) -->
      <div v-if="folder.subdirs && folder.subdirs.length > 0" class="p-4 border-b border-zinc-800/80 bg-zinc-950/50">
        <h2 class="text-xs font-semibold text-zinc-500 uppercase tracking-wider mb-3">Folders</h2>
        <div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 gap-3">
          <Folder
            v-for="item in folder.subdirs"
            :key="item"
            :name="item"
            :link="`${URL}/view?folder=${encodeURIComponent(buildItemPath(item))}`"
          />
        </div>
      </div>

      <!-- Files Section (Scrollable Vertical List) -->
      <div class="flex-1 max-h-[480px] overflow-y-auto">
        <div class="bg-zinc-900/40 px-4 py-2 border-b border-zinc-800/60 text-[10px] text-zinc-500 uppercase tracking-wider grid grid-cols-12 gap-2">
          <span class="col-span-7">Name</span>
          <span class="col-span-3">Size</span>
          <span class="col-span-2 text-right">Action</span>
        </div>

        <div v-if="folder.files && folder.files.length > 0" class="divide-y divide-zinc-800/60">
          <File
            v-for="item in folder.files"
            :key="item.name"
            :name="item.name"
            :size="item.size"
            :link="`${URL}/download?item=${encodeURIComponent(buildItemPath(item.name))}`"
          />
        </div>

        <div v-if="(!folder.subdirs || folder.subdirs.length === 0) && (!folder.files || folder.files.length === 0)" class="py-12 text-center text-zinc-600 text-xs">
          Directory is empty.
        </div>
      </div>
    </div>
  </div>
</template>
