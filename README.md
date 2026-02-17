# gitdoc

将 Git 记录转换为结构化 Markdown 文档文件的 CLI 工具。

## 为什么需要 gitdoc？

IDE Agent（Gemini、Cursor 等）运行 `git log` / `git diff` 时，输出经过 **shell 管道 → 终端渲染**，导致：

| 问题 | 原因 | gitdoc 解决方案 |
|------|------|----------------|
| 截断 | 管道/终端缓冲区限制 | 写入物理文件，无长度限制 |
| 编码异常 | UTF-8 经不同 shell 多次转换 | Go 直接写 UTF-8 文件 |
| 列宽混乱 | 终端 80 列强制换行 | Markdown 无列宽约束 |
| 分页器干扰 | `less`/`more` 非交互行为 | 完全绕开分页器 |

## 工作原理

```
gitdoc log  →  调用 git CLI（禁用分页器/强制 UTF-8）
            →  解析结构化输出
            →  渲染为 Markdown
            →  写入 .gitdoc/log.md
            →  stdout 输出文件路径
            →  Agent 用 view_file 读取（零损耗）
```

## 安装

```bash
go install github.com/trynewthin/gitdoc@latest
```

或从源码构建：

```bash
git clone https://github.com/trynewthin/gitdoc.git
cd gitdoc
go build -o gitdoc .
```

## 使用

```bash
# 默认：写入 .gitdoc/ 目录下的 .md 文件
gitdoc log                          # → .gitdoc/log.md
gitdoc diff --staged                # → .gitdoc/diff.md
gitdoc status                       # → .gitdoc/status.md
gitdoc show HEAD~1                  # → .gitdoc/show.md
gitdoc blame main.go                # → .gitdoc/blame.md

# 过滤
gitdoc log -n 10                    # 最近 10 条
gitdoc log --since="2024-01-01"     # 日期过滤
gitdoc log --author="alice"         # 作者过滤
gitdoc log --grep="fix"             # 消息搜索

# 输出格式
gitdoc log --json                   # → .gitdoc/log.json
gitdoc log --stdout                 # 打印到 stdout
gitdoc log --out report.md          # 自定义输出路径
```

## 命令

| 命令 | 说明 | 输出文件 |
|------|------|----------|
| `log` | 提交历史 | `.gitdoc/log.md` |
| `diff` | 变更差异 | `.gitdoc/diff.md` |
| `status` | 仓库状态 | `.gitdoc/status.md` |
| `show` | 指定提交详情 | `.gitdoc/show.md` |
| `blame` | 文件逐行追溯 | `.gitdoc/blame.md` |

## 全局标志

| 标志 | 说明 |
|------|------|
| `--json` | JSON 格式输出 |
| `--stdout` | 打印到 stdout 而非写文件 |
| `--out FILE` | 自定义输出文件路径 |
| `--dir DIR` | 指定 git 仓库目录 |

## 构建

构建脚本会为每个平台生成**完整的自包含技能目录**（二进制 + SKILL.md）：

```bash
# Windows
powershell -ExecutionPolicy Bypass -File build.ps1

# Linux/macOS
bash build.sh
```

构建产物在 `dist/` 下：

```
dist/
├── windows/gitdoc/          # 复制到 Windows 技能目录
│   ├── SKILL.md
│   └── gitdoc.exe
├── linux/gitdoc/            # 复制到 Linux 技能目录
│   ├── SKILL.md
│   └── gitdoc
├── darwin/gitdoc/           # 复制到 macOS Intel 技能目录
│   ├── SKILL.md
│   └── gitdoc
└── darwin-arm64/gitdoc/     # 复制到 macOS Apple Silicon 技能目录
    ├── SKILL.md
    └── gitdoc
```

### 部署

将对应平台的 `gitdoc/` 文件夹复制到 IDE 的技能目录即可：

```bash
# 示例：Gemini CLI
cp -r dist/windows/gitdoc ~/.gemini/skills/
```

## 项目结构

```
gitdoc/
├── main.go              # 入口
├── go.mod
├── internal/
│   ├── cli/             # 命令定义与标志解析
│   │   ├── root.go      # 主命令路由
│   │   ├── commands.go  # 子命令实现
│   │   └── flags.go     # 全局标志与输出逻辑
│   ├── git/             # Git CLI 封装
│   │   ├── exec.go      # 命令执行（禁分页器/强制 UTF-8）
│   │   ├── log.go       # git log 解析
│   │   ├── diff.go      # git diff 解析
│   │   ├── status.go    # git status 解析（porcelain v2）
│   │   ├── show.go      # git show 解析
│   │   ├── blame.go     # git blame 解析（porcelain）
│   │   └── util.go      # 通用工具函数
│   └── render/          # 输出渲染
│       ├── markdown.go  # Markdown 渲染
│       └── json.go      # JSON 渲染
├── build.ps1            # Windows 构建脚本
├── build.sh             # Linux/macOS 构建脚本
├── SKILL.md             # AI Agent 操作指南（构建时复制到 dist）
└── README.md
```

## 许可证

MIT
