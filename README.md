
# Mark 文件浏览系统

一个简单的文件浏览与文档阅读系统，后端使用 Golang，前端使用 Vue 3 + TypeScript。

## 功能
- 目录浏览与文件列表
- 文件名称/内容搜索
- 支持正则搜索（前端勾选“正则”）
- Markdown 渲染（支持 KaTeX、Mermaid）
- PDF 在线预览
- Word（docx）渲染
- Draw.io 文件预览
- Draw.io 离线渲染（通过本地 draw.io 资源）
- 图片预览与文件下载
- 文件 Git 信息展示
- 首页以博客主页风格展示最近文件

## 目录结构
```
mark/
  backend/     # Go 后端
  frontend/    # Vue 3 前端
  files/       # 默认文件目录（可替换为你的资料库）
```

## 快速开始

### 1) 启动后端
```
cd mark/backend
go run main.go
```

默认读取 `../files` 目录，服务地址为 `http://localhost:8080`。

可用环境变量：
- `MARK_ADDR`：监听地址，默认 `:8080`
- `MARK_FILES_DIR`：文件根目录，默认 `./files`
- `MARK_EXCLUDE_REGEX`：排除文件/文件夹的正则（逗号或分号分隔）
- `MARK_SHOW_DOT`：是否显示以 `.` 开头的文件/目录（默认隐藏，设置为 `1`/`true` 显示）
- `MARK_STATIC_DIR`：前端静态资源目录（用于 Docker 一体化部署）

前端离线 Draw.io 资源：
- 默认 `npm install` 会从 draw.io GitHub 仓库下载静态资源到 `frontend/public/drawio`
- 如需使用本地资源，设置 `MARK_DRAWIO_WEBAPP=/path/to/drawio/webapp`
- 可使用国内镜像下载，设置 `MARK_DRAWIO_URLS=https://gitee.com/mirrors/drawio/repository/archive/dev.tar.gz,https://github.com/jgraph/drawio/archive/refs/heads/dev.tar.gz`

## Docker 编译与打包
```
docker build -t mark:latest .
docker run --rm -p 8080:8080 -v /path/to/files:/data mark:latest
```

### 2) 启动前端
```
cd mark/frontend
npm install
npm run dev
```

前端默认访问 `http://localhost:8080`。如需修改后端地址：

```
VITE_API_BASE=http://localhost:8080 npm run dev
```

## 文件类型支持
- `*.md` / `*.markdown`：Markdown 渲染
- `*.pdf`：浏览器内嵌预览
- `*.docx`：Word 文档渲染
- 其他文本：以纯文本预览

## 说明
1. 默认从 `files/` 目录读取文件，你可以直接把自己的内容放进去。
2. 若需部署，可先 `npm run build` 后再通过任意静态服务器托管前端 `dist/`。
