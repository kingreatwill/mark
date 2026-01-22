<template>
  <div class="app">
    <header class="topbar">
      <div class="brand">
        <div class="brand-title">Mark</div>
        <div class="brand-subtitle">文件浏览与文档阅读</div>
      </div>
      <div class="path">
        <span class="label">当前位置</span>
        <span class="crumb" @click="goRoot">/</span>
        <span
          v-for="(crumb, index) in breadcrumbs"
          :key="crumb.path"
          class="crumb"
          @click="goToPath(crumb.path)"
        >
          {{ crumb.label }}
        </span>
      </div>
    </header>

    <div class="content">
      <aside class="sidebar">
        <div class="sidebar-header">
          <div class="title">目录</div>
          <button class="refresh" @click="loadEntries(currentPath)">
            刷新
          </button>
        </div>
        <div class="search">
          <input
            v-model="searchQuery"
            class="search-input"
            type="text"
            placeholder="搜索文件名或内容"
            @keydown.enter="runSearch"
          />
          <div class="search-modes">
            <button
              class="search-mode"
              :class="{ active: searchMode === 'name' }"
              @click="setSearchMode('name')"
            >
              文件名
            </button>
            <button
              class="search-mode"
              :class="{ active: searchMode === 'content' }"
              @click="setSearchMode('content')"
            >
              内容
            </button>
            <button
              class="search-mode"
              :class="{ active: searchMode === 'both' }"
              @click="setSearchMode('both')"
            >
              全部
            </button>
          </div>
          <label class="search-scope">
            <input v-model="searchInCurrent" type="checkbox" />
            仅当前目录
          </label>
          <label class="search-scope">
            <input v-model="searchRegex" type="checkbox" />
            正则
          </label>
          <div class="search-actions">
            <button class="search-run" @click="runSearch">搜索</button>
            <button v-if="searchQuery" class="search-clear" @click="clearSearch">
              清除
            </button>
          </div>
        </div>

        <div v-if="!showSearchResults" class="entry-list">
          <div
            v-for="entry in sortedEntries"
            :key="entry.path"
            class="entry"
            :class="{ active: selectedFile?.path === entry.path }"
            @click="entry.isDir ? openDir(entry) : openFile(entry)"
          >
            <span class="entry-icon">{{ entry.isDir ? "📁" : "📄" }}</span>
            <span class="entry-name">{{ entry.name }}</span>
            <span class="entry-meta" v-if="!entry.isDir">
              {{ formatSize(entry.size) }}
            </span>
          </div>
          <div v-if="entries.length === 0" class="empty">
            目录为空
          </div>
        </div>

        <div v-else class="search-results">
          <div v-if="isSearching" class="search-status">搜索中...</div>
          <div v-else-if="searchResults.length === 0" class="search-status">
            未找到结果
          </div>
          <div v-else>
            <div
              v-for="result in searchResults"
              :key="result.path"
              class="search-item"
              :class="{ active: selectedFile?.path === result.path }"
              @click="openFile(result)"
            >
              <div class="search-item-title">
                <span class="entry-icon">🔍</span>
                <span class="entry-name">{{ result.name }}</span>
              </div>
              <div v-if="result.snippet" class="search-snippet">
                {{ result.snippet }}
              </div>
              <div class="search-path">{{ result.path }}</div>
            </div>
          </div>
        </div>
      </aside>

      <main class="viewer">
        <section v-if="!selectedFile" class="home">
          <div class="hero">
            <h1>欢迎回来</h1>
            <p>以博客主页的方式浏览你的知识与文件。</p>
          </div>
          <div class="cards">
            <div v-for="file in recentFiles" :key="file.path" class="card">
              <div class="card-title">{{ file.name }}</div>
              <div class="card-meta">
                {{ formatDate(file.modTime) }} · {{ formatSize(file.size) }}
              </div>
              <button class="card-action" @click="openFile(file)">
                阅读
              </button>
            </div>
          </div>
        </section>

        <section v-else class="document">
          <div class="doc-header">
            <div class="doc-title">{{ selectedFile.name }}</div>
            <div class="doc-meta">
              {{ formatDate(selectedFile.modTime) }} ·
              {{ formatSize(selectedFile.size) }}
            </div>
            <div class="doc-actions">
              <a class="download" :href="downloadUrl" target="_blank" rel="noreferrer">
                下载
              </a>
            </div>
            <div v-if="gitInfo?.available" class="git-info">
              <span v-if="gitInfo.status && gitInfo.status !== 'clean'">
                状态: {{ gitInfo.status }}
              </span>
              <span v-if="gitInfo.summary">
                提交: {{ gitInfo.summary }}
              </span>
              <span v-if="gitInfo.commitHash">
                ({{ gitInfo.commitHash.slice(0, 7) }})
              </span>
              <span v-if="gitInfo.author">作者: {{ gitInfo.author }}</span>
              <span v-if="gitInfo.date">时间: {{ formatDate(gitInfo.date) }}</span>
            </div>
          </div>

          <div v-if="viewType === 'markdown'" class="markdown" v-html="fileHtml" />

          <img v-else-if="viewType === 'image'" class="image" :src="fileUrl" />

          <div v-else-if="viewType === 'table'" class="table">
            <table>
              <thead>
                <tr>
                  <th v-for="(head, index) in tableHeaders" :key="index">
                    {{ head || "-" }}
                  </th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="(row, rowIndex) in tableData" :key="rowIndex">
                  <td v-for="(cell, cellIndex) in row" :key="cellIndex">
                    {{ cell }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <iframe
            v-else-if="viewType === 'drawio'"
            class="drawio"
            ref="drawioFrame"
            :src="drawioUrl"
            @load="loadDrawio"
          ></iframe>

          <iframe
            v-else-if="viewType === 'pdf'"
            class="pdf"
            :src="fileUrl"
          ></iframe>

          <div
            v-else-if="viewType === 'docx'"
            class="docx"
            v-html="fileHtml"
          />

          <pre v-else-if="viewType === 'text'" class="text">{{ fileText }}</pre>

          <div v-else class="unsupported">
            暂不支持渲染该文件类型，请下载查看。
            <a :href="downloadUrl" target="_blank" rel="noreferrer">下载文件</a>
          </div>
        </section>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from "vue";
import MarkdownIt from "markdown-it";
import { katex as katexPlugin } from "@mdit/plugin-katex";
import markdownItAnchor from "markdown-it-anchor";
import markdownItToc from "markdown-it-toc-done-right";
import mammoth from "mammoth";
import mermaid from "mermaid";
import Papa from "papaparse";
import readXlsxFile from "read-excel-file";
import "katex/dist/katex.min.css";

type Entry = {
  name: string;
  path: string;
  isDir: boolean;
  size: number;
  modTime: string;
};

type SearchResult = Entry & {
  snippet?: string;
};

type GitInfo = {
  available: boolean;
  commitHash?: string;
  author?: string;
  date?: string;
  summary?: string;
  status?: string;
};

const apiBase = (() => {
  const envBase = (import.meta as ImportMeta).env?.VITE_API_BASE?.toString();
  if (envBase) {
    return envBase;
  }
  if (typeof window === "undefined") {
    return "http://localhost:8080";
  }
  const { hostname, port, origin } = window.location;
  if (hostname === "localhost" && (port === "5173" || port === "4173")) {
    return "http://localhost:8080";
  }
  return origin;
})();

const currentPath = ref("");
const entries = ref<Entry[]>([]);
const selectedFile = ref<Entry | null>(null);
const viewType = ref<
  "markdown" | "pdf" | "docx" | "text" | "image" | "table" | "drawio" | "unknown"
>("unknown");
const fileHtml = ref("");
const fileText = ref("");
const gitInfo = ref<GitInfo | null>(null);
const searchQuery = ref("");
const searchMode = ref<"name" | "content" | "both">("name");
const searchInCurrent = ref(true);
const searchResults = ref<SearchResult[]>([]);
const isSearching = ref(false);
const searchRegex = ref(false);
let searchTimer: number | null = null;
const tableData = ref<string[][]>([]);
const tableHeaders = ref<string[]>([]);
const drawioFrame = ref<HTMLIFrameElement | null>(null);
const drawioXml = ref("");
const drawioReady = ref(false);

const imageExtensions = new Set(["png", "jpg", "jpeg", "gif", "webp", "svg"]);
const csvExtensions = new Set(["csv"]);
const excelExtensions = new Set(["xlsx"]);
const drawioExtensions = new Set(["drawio"]);

const markdown = new MarkdownIt({
  html: true,
  linkify: true,
  typographer: true
});
markdown.use(katexPlugin);
const slugifyHeading = (value: string) =>
  value
    .trim()
    .toLowerCase()
    .replace(/[^\w\u4e00-\u9fa5 -]/g, "")
    .replace(/\s+/g, "-");
markdown.use(markdownItAnchor, {
  slugify: slugifyHeading
});
markdown.use(markdownItToc, {
  listType: "ol",
  level: 2,
  slugify: slugifyHeading
});
const defaultFence =
  markdown.renderer.rules.fence ??
  ((tokens, idx, options, env, self) => self.renderToken(tokens, idx, options));
markdown.renderer.rules.fence = (tokens, idx, options, env, self) => {
  const token = tokens[idx];
  const info = token.info.trim();
  if (info === "mermaid") {
    return `<div class="mermaid">${markdown.utils.escapeHtml(
      token.content
    )}</div>`;
  }
  return defaultFence(tokens, idx, options, env, self);
};

const sortedEntries = computed(() => {
  return [...entries.value].sort((a, b) => {
    if (a.isDir !== b.isDir) {
      return a.isDir ? -1 : 1;
    }
    return a.name.localeCompare(b.name);
  });
});

const recentFiles = computed(() => {
  return [...entries.value]
    .filter((entry) => !entry.isDir)
    .sort((a, b) => b.modTime.localeCompare(a.modTime))
    .slice(0, 6);
});

const breadcrumbs = computed(() => {
  if (!currentPath.value) {
    return [];
  }
  const parts = currentPath.value.split("/").filter(Boolean);
  return parts.map((part, index) => ({
    label: part,
    path: parts.slice(0, index + 1).join("/")
  }));
});

const fileUrl = computed(() => {
  if (!selectedFile.value) {
    return "";
  }
  return `${apiBase}/api/file?path=${encodeURIComponent(
    selectedFile.value.path
  )}`;
});

const downloadUrl = computed(() => {
  if (!selectedFile.value) {
    return "";
  }
  return `${apiBase}/api/download?path=${encodeURIComponent(
    selectedFile.value.path
  )}`;
});

const drawioUrl = computed(() => {
  if (!selectedFile.value) {
    return "";
  }
  const filePath = selectedFile.value.path;
  if (!filePath.toLowerCase().endsWith(".drawio")) {
    return "";
  }
  return `/drawio/index.html?embed=1&proto=json&spin=1&nav=1&layers=1&ui=min&title=${encodeURIComponent(
    selectedFile.value.name
  )}`;
});

const showSearchResults = computed(() => searchQuery.value.trim().length > 0);

async function loadEntries(path: string) {
  const url = `${apiBase}/api/list?path=${encodeURIComponent(path)}`;
  const response = await fetch(url);
  if (!response.ok) {
    entries.value = [];
    return;
  }
  const payload = await response.json();
  entries.value = payload.entries ?? [];
}

function normalizePathValue(value: string) {
  let normalized = value.trim();
  if (normalized.startsWith("/")) {
    normalized = normalized.slice(1);
  }
  if (normalized.endsWith("/") && normalized.length > 1) {
    normalized = normalized.slice(0, -1);
  }
  return normalized;
}

function syncUrl(path: string) {
  const url = new URL(window.location.href);
  if (path) {
    url.searchParams.set("path", path);
  } else {
    url.searchParams.delete("path");
  }
  history.replaceState({}, "", url);
}

async function getEntryByPath(path: string) {
  const url = `${apiBase}/api/stat?path=${encodeURIComponent(path)}`;
  const response = await fetch(url);
  if (!response.ok) {
    return null;
  }
  return (await response.json()) as Entry;
}

function getDirFromPath(path: string) {
  const parts = path.split("/").filter(Boolean);
  return parts.slice(0, -1).join("/");
}

async function applyPathFromUrl() {
  const url = new URL(window.location.href);
  const rawPath = url.searchParams.get("path")?.trim() ?? "";
  const path = normalizePathValue(rawPath);
  if (!path) {
    await loadEntries(currentPath.value);
    return;
  }
  const entry = await getEntryByPath(path);
  if (!entry) {
    const dirPath = path;
    const listUrl = `${apiBase}/api/list?path=${encodeURIComponent(dirPath)}`;
    const listResponse = await fetch(listUrl);
    if (listResponse.ok) {
      currentPath.value = dirPath;
      selectedFile.value = null;
      syncUrl(dirPath);
      await loadEntries(dirPath);
      return;
    }
    await loadEntries(currentPath.value);
    return;
  }
  if (entry.isDir) {
    currentPath.value = entry.path;
    selectedFile.value = null;
    syncUrl(entry.path);
    await loadEntries(entry.path);
    return;
  }
  const dirPath = getDirFromPath(entry.path);
  currentPath.value = dirPath;
  await loadEntries(dirPath);
  await openFile(entry);
}

async function runSearch() {
  const query = searchQuery.value.trim();
  if (!query) {
    searchResults.value = [];
    return;
  }
  isSearching.value = true;
  const scopePath = searchInCurrent.value ? currentPath.value : "";
  const url = `${apiBase}/api/search?query=${encodeURIComponent(
    query
  )}&mode=${searchMode.value}&path=${encodeURIComponent(scopePath)}${
    searchRegex.value ? "&regex=1" : ""
  }`;
  try {
    const response = await fetch(url);
    if (!response.ok) {
      searchResults.value = [];
      return;
    }
    const payload = await response.json();
    searchResults.value = (payload.matches ?? []).map((match: SearchResult) => ({
      ...match,
      isDir: false
    }));
  } finally {
    isSearching.value = false;
  }
}

function clearSearch() {
  searchQuery.value = "";
  searchResults.value = [];
}

function setSearchMode(mode: "name" | "content" | "both") {
  searchMode.value = mode;
}

async function loadGitInfo(path: string) {
  const url = `${apiBase}/api/git?path=${encodeURIComponent(path)}`;
  try {
    const response = await fetch(url);
    if (!response.ok) {
      gitInfo.value = null;
      return;
    }
    gitInfo.value = (await response.json()) as GitInfo;
  } catch {
    gitInfo.value = null;
  }
}

async function renderMermaid() {
  await nextTick();
  const nodes = Array.from(
    document.querySelectorAll(".markdown .mermaid")
  ) as HTMLElement[];
  if (nodes.length === 0) {
    return;
  }
  try {
    mermaid.initialize({ startOnLoad: false });
    if (typeof mermaid.run === "function") {
      await mermaid.run({ nodes });
      return;
    }
    mermaid.init(undefined, nodes);
  } catch {
    // ignore mermaid rendering errors
  }
}

function loadDrawio() {
  if (!drawioFrame.value || !drawioXml.value || !drawioReady.value) {
    return;
  }
  drawioFrame.value.contentWindow?.postMessage(
    JSON.stringify({
      action: "load",
      xml: drawioXml.value
    }),
    "*"
  );
}

function scrollToHash() {
  const raw = window.location.hash;
  if (!raw) {
    return;
  }
  const decoded = decodeURIComponent(raw.slice(1));
  const target = document.getElementById(decoded);
  if (target) {
    target.scrollIntoView({ behavior: "smooth", block: "start" });
  }
}

async function openDir(entry: Entry) {
  currentPath.value = entry.path;
  selectedFile.value = null;
  fileHtml.value = "";
  fileText.value = "";
  viewType.value = "unknown";
  gitInfo.value = null;
  tableData.value = [];
  tableHeaders.value = [];
  drawioXml.value = "";
  drawioReady.value = false;
  syncUrl(entry.path);
  await loadEntries(entry.path);
}

async function openFile(entry: Entry) {
  const dirPath = getDirFromPath(entry.path);
  if (dirPath !== currentPath.value) {
    currentPath.value = dirPath;
    await loadEntries(dirPath);
  }
  selectedFile.value = entry;
  fileHtml.value = "";
  fileText.value = "";
  viewType.value = "unknown";
  gitInfo.value = null;
  tableData.value = [];
  tableHeaders.value = [];
  drawioXml.value = "";
  drawioReady.value = false;
  syncUrl(entry.path);
  void loadGitInfo(entry.path);

  const ext = entry.name.split(".").pop()?.toLowerCase() ?? "";
  if (ext === "md" || ext === "markdown") {
    const response = await fetch(fileUrl.value);
    fileText.value = await response.text();
    fileHtml.value = markdown.render(fileText.value);
    viewType.value = "markdown";
    await renderMermaid();
    await nextTick();
    scrollToHash();
    return;
  }

  if (imageExtensions.has(ext)) {
    viewType.value = "image";
    return;
  }

  if (drawioExtensions.has(ext)) {
    const response = await fetch(fileUrl.value);
    drawioXml.value = await response.text();
    viewType.value = "drawio";
    await nextTick();
    loadDrawio();
    return;
  }

  if (csvExtensions.has(ext)) {
    const response = await fetch(fileUrl.value);
    const csvText = await response.text();
    const parsed = Papa.parse<string[]>(csvText, {
      skipEmptyLines: true
    });
    if (Array.isArray(parsed.data) && parsed.data.length > 0) {
      tableHeaders.value = parsed.data[0].map((cell) => cell ?? "");
      tableData.value = parsed.data.slice(1).map((row) =>
        row.map((cell) => cell ?? "")
      );
      viewType.value = "table";
      return;
    }
  }

  if (ext === "xls") {
    fileText.value = "暂不支持 xls 预览，请下载或转换为 xlsx。";
    viewType.value = "text";
    return;
  }

  if (excelExtensions.has(ext)) {
    const response = await fetch(fileUrl.value);
    const blob = await response.blob();
    const rows = await readXlsxFile(blob);
    if (Array.isArray(rows) && rows.length > 0) {
      tableHeaders.value = (rows[0] ?? []).map((cell) =>
        cell == null ? "" : String(cell)
      );
      tableData.value = rows.slice(1).map((row) =>
        row.map((cell) => (cell == null ? "" : String(cell)))
      );
      viewType.value = "table";
      return;
    }
  }

  if (ext === "pdf") {
    viewType.value = "pdf";
    return;
  }

  if (ext === "docx") {
    const response = await fetch(fileUrl.value);
    const buffer = await response.arrayBuffer();
    const result = await mammoth.convertToHtml({ arrayBuffer: buffer });
    fileHtml.value = result.value;
    viewType.value = "docx";
    return;
  }

  const response = await fetch(fileUrl.value);
  if (response.ok) {
    fileText.value = await response.text();
    viewType.value = "text";
    return;
  }

  viewType.value = "unknown";
}

function goRoot() {
  currentPath.value = "";
  selectedFile.value = null;
  gitInfo.value = null;
  drawioXml.value = "";
  drawioReady.value = false;
  syncUrl("");
  loadEntries("");
}

function goToPath(path: string) {
  currentPath.value = path;
  selectedFile.value = null;
  gitInfo.value = null;
  drawioXml.value = "";
  drawioReady.value = false;
  syncUrl(path);
  loadEntries(path);
}

function handleDrawioMessage(event: MessageEvent) {
  const frameWindow = drawioFrame.value?.contentWindow;
  if (!frameWindow || event.source !== frameWindow) {
    return;
  }
  let payload: { event?: string } | null = null;
  if (typeof event.data === "string") {
    try {
      payload = JSON.parse(event.data) as { event?: string };
    } catch {
      return;
    }
  } else if (typeof event.data === "object" && event.data) {
    payload = event.data as { event?: string };
  }
  if (!payload?.event) {
    return;
  }
  if (payload.event === "ready" || payload.event === "init") {
    drawioReady.value = true;
    loadDrawio();
  }
}

function formatSize(bytes: number) {
  if (bytes < 1024) {
    return `${bytes} B`;
  }
  const kb = bytes / 1024;
  if (kb < 1024) {
    return `${kb.toFixed(1)} KB`;
  }
  const mb = kb / 1024;
  if (mb < 1024) {
    return `${mb.toFixed(1)} MB`;
  }
  const gb = mb / 1024;
  return `${gb.toFixed(1)} GB`;
}

function formatDate(value: string) {
  if (!value) {
    return "";
  }
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return value;
  }
  return date.toLocaleString("zh-CN", {
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit"
  });
}

onMounted(() => {
  applyPathFromUrl();
  window.addEventListener("message", handleDrawioMessage);
  window.addEventListener("hashchange", scrollToHash);
});

onBeforeUnmount(() => {
  window.removeEventListener("message", handleDrawioMessage);
  window.removeEventListener("hashchange", scrollToHash);
  if (searchTimer) {
    window.clearTimeout(searchTimer);
    searchTimer = null;
  }
});

watch(searchQuery, (value) => {
  const normalized = value.trim();
  if (!normalized) {
    clearSearch();
    return;
  }
  if (searchTimer) {
    window.clearTimeout(searchTimer);
  }
  searchTimer = window.setTimeout(() => {
    runSearch();
  }, 300);
});

watch([searchMode, searchInCurrent, searchRegex], () => {
  if (searchQuery.value.trim()) {
    runSearch();
  }
});
</script>

<style scoped>
:root {
  color-scheme: light;
}

.app {
  min-height: 100vh;
  background: #f5f6fb;
  color: #1e1f24;
  display: flex;
  flex-direction: column;
}

.topbar {
  background: #ffffff;
  padding: 24px 32px;
  border-bottom: 1px solid #e3e6f0;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.brand-title {
  font-size: 22px;
  font-weight: 700;
}

.brand-subtitle {
  font-size: 14px;
  color: #6b7280;
}

.path {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  align-items: center;
  font-size: 13px;
  color: #4b5563;
}

.path .label {
  font-weight: 600;
}

.crumb {
  cursor: pointer;
  padding: 2px 6px;
  border-radius: 6px;
  background: #eef1f8;
}

.content {
  display: grid;
  grid-template-columns: 280px 1fr;
  gap: 0;
  flex: 1;
  min-height: 0;
}

.sidebar {
  background: #ffffff;
  border-right: 1px solid #e3e6f0;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.sidebar-header {
  padding: 20px 20px 12px;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.search {
  padding: 0 20px 16px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.search-input {
  border: 1px solid #e5e7eb;
  border-radius: 10px;
  padding: 8px 10px;
  font-size: 13px;
}

.search-modes {
  display: flex;
  gap: 6px;
}

.search-mode {
  border: 1px solid #e5e7eb;
  background: #ffffff;
  color: #4b5563;
  padding: 4px 10px;
  border-radius: 999px;
  cursor: pointer;
  font-size: 12px;
}

.search-mode.active {
  background: #2563eb;
  color: #ffffff;
  border-color: #2563eb;
}

.search-scope {
  font-size: 12px;
  color: #6b7280;
  display: flex;
  gap: 6px;
  align-items: center;
}

.search-actions {
  display: flex;
  gap: 8px;
}

.search-run,
.search-clear {
  border: none;
  padding: 6px 12px;
  border-radius: 999px;
  cursor: pointer;
  font-size: 12px;
}

.search-run {
  background: #2563eb;
  color: #ffffff;
}

.search-clear {
  background: #f3f4f6;
  color: #4b5563;
}

.sidebar .title {
  font-weight: 600;
}

.refresh {
  border: none;
  background: #eff4ff;
  color: #2563eb;
  padding: 6px 12px;
  border-radius: 999px;
  cursor: pointer;
}

.entry-list {
  padding: 0 12px 24px;
  overflow-y: auto;
  flex: 1;
}

.search-results {
  padding: 0 12px 24px;
  overflow-y: auto;
  flex: 1;
}

.search-item {
  padding: 12px 10px;
  border-radius: 12px;
  cursor: pointer;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.search-item:hover {
  background: #f3f5ff;
}

.search-item.active {
  background: #e5ebff;
}

.search-item-title {
  display: flex;
  align-items: center;
  gap: 8px;
}

.search-snippet {
  font-size: 12px;
  color: #374151;
  line-height: 1.5;
}

.search-path {
  font-size: 11px;
  color: #9ca3af;
}

.search-status {
  padding: 20px;
  color: #9ca3af;
  font-size: 13px;
}

.entry {
  display: flex;
  gap: 8px;
  align-items: center;
  padding: 10px 8px;
  border-radius: 10px;
  cursor: pointer;
  transition: background 0.15s ease;
}

.entry:hover {
  background: #f3f5ff;
}

.entry.active {
  background: #e5ebff;
}

.entry-name {
  flex: 1;
  font-size: 14px;
}

.entry-meta {
  font-size: 12px;
  color: #6b7280;
}

.empty {
  padding: 20px;
  color: #9ca3af;
}

.viewer {
  padding: 32px 40px;
  overflow-y: auto;
}

.hero {
  background: linear-gradient(120deg, #1d4ed8, #60a5fa);
  color: #ffffff;
  padding: 36px;
  border-radius: 18px;
}

.hero h1 {
  font-size: 28px;
  margin: 0 0 8px;
}

.hero p {
  margin: 0;
  font-size: 15px;
  opacity: 0.9;
}

.cards {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 16px;
  margin-top: 24px;
}

.card {
  background: #ffffff;
  border-radius: 16px;
  padding: 20px;
  box-shadow: 0 12px 24px rgba(15, 23, 42, 0.08);
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.card-title {
  font-weight: 600;
}

.card-meta {
  font-size: 12px;
  color: #6b7280;
}

.card-action {
  align-self: flex-start;
  border: none;
  background: #2563eb;
  color: white;
  padding: 8px 14px;
  border-radius: 999px;
  cursor: pointer;
}

.document {
  background: #ffffff;
  border-radius: 16px;
  padding: 24px;
  min-height: 60vh;
  box-shadow: 0 12px 24px rgba(15, 23, 42, 0.06);
}

.doc-header {
  margin-bottom: 16px;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.doc-title {
  font-size: 20px;
  font-weight: 600;
}

.doc-meta {
  font-size: 12px;
  color: #6b7280;
  margin-top: 4px;
}

.doc-actions {
  margin-top: 6px;
}

.download {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 12px;
  background: #eff4ff;
  color: #2563eb;
  border-radius: 999px;
  text-decoration: none;
  font-size: 12px;
}

.git-info {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  font-size: 12px;
  color: #6b7280;
}

.markdown :deep(h1),
.markdown :deep(h2),
.markdown :deep(h3) {
  margin-top: 20px;
}

.markdown :deep(p) {
  line-height: 1.7;
}

.markdown :deep(.mermaid) {
  margin: 12px 0;
}

.pdf {
  width: 100%;
  min-height: 75vh;
  border: none;
}

.drawio {
  width: 100%;
  min-height: 75vh;
  border: none;
}

.image {
  max-width: 100%;
  display: block;
  border-radius: 12px;
  box-shadow: 0 8px 18px rgba(15, 23, 42, 0.08);
}

.table {
  overflow: auto;
  border: 1px solid #e5e7eb;
  border-radius: 12px;
}

.table table {
  width: 100%;
  border-collapse: collapse;
  font-size: 13px;
}

.table th,
.table td {
  border-bottom: 1px solid #f3f4f6;
  padding: 8px 10px;
  text-align: left;
  white-space: nowrap;
}

.table th {
  background: #f9fafb;
  font-weight: 600;
  position: sticky;
  top: 0;
  z-index: 1;
}

.docx {
  line-height: 1.7;
}

.text {
  background: #0f172a;
  color: #e2e8f0;
  padding: 16px;
  border-radius: 12px;
  overflow-x: auto;
  white-space: pre-wrap;
}

.unsupported {
  color: #6b7280;
}

.unsupported a {
  color: #2563eb;
  margin-left: 8px;
}

@media (max-width: 960px) {
  .content {
    grid-template-columns: 1fr;
  }

  .sidebar {
    border-right: none;
    border-bottom: 1px solid #e3e6f0;
  }
}
</style>
