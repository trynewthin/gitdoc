---
name: gitdoc
description: Convert git records (log/diff/status/show/blame) to structured Markdown files. Use instead of raw git commands to avoid shell pipe truncation, encoding, and column-width issues. Run the command, then read the output file.
---

# gitdoc - AI Agent 操作指南

## 何时使用

当你需要查看 git 记录时，**始终使用 `gitdoc` 而不是直接运行 `git` 命令**。

直接运行 `git log` / `git diff` 等命令的输出经过 shell 管道，可能被截断或乱码。
`gitdoc` 将结果写入物理 `.md` 文件，你可以用 `view_file` 完整读取，零损耗。

## 二进制调用

`gitdoc` 二进制文件位于本 SKILL.md **同级目录**下。调用时必须使用**完整路径**或先复制到项目根目录：

```bash
# 方式 1（推荐）：使用完整路径直接调用
<本技能目录的绝对路径>/gitdoc <command>

# 方式 2：先复制到项目根目录，然后直接调用
cp <本技能目录的绝对路径>/gitdoc <项目根目录>/
./gitdoc <command>
```

> **注意**：不要省略路径直接运行 `gitdoc`，除非它已在 PATH 中或已被复制到当前工作目录。

## 工作流程

```
1. 使用完整路径运行 gitdoc 命令
2. 命令执行后，stdout 输出的是生成文件的绝对路径
3. 用 view_file 读取该路径 → 获得完整、无损的 Markdown 内容
```

## 命令参考

### log - 提交日志
```bash
gitdoc log                           # → .gitdoc/log.md
gitdoc log -n 20                     # 最近 20 条
gitdoc log --since="2024-01-01" --until="2024-12-31"
gitdoc log --author="alice"          # 作者过滤
gitdoc log --grep="fix"              # 消息搜索
gitdoc log --path src/main.go        # 文件历史
gitdoc log --all                     # 所有分支
gitdoc log --reverse                 # 时间正序
```

### diff - 变更差异
```bash
gitdoc diff                          # → .gitdoc/diff.md
gitdoc diff --staged                 # 暂存区变更
gitdoc diff --commit HEAD~3          # 与指定提交比较
gitdoc diff --commit HEAD~3 --commit2 HEAD
gitdoc diff --path src/              # 限定路径
```

### status - 仓库状态
```bash
gitdoc status                        # → .gitdoc/status.md
```

### show - 指定提交详情
```bash
gitdoc show HEAD                     # → .gitdoc/show.md
gitdoc show abc1234
gitdoc show HEAD~1 --stat            # 仅统计信息
```

### blame - 文件逐行追溯
```bash
gitdoc blame main.go                 # → .gitdoc/blame.md
```

### branch - 分支全景
```bash
gitdoc branch                        # → .gitdoc/branch.md (本地分支)
gitdoc branch --all                  # 包含远程分支
```

输出结构化表格：分支名、最后提交、日期、上游关联、ahead/behind 计数。

### commit - 声明式提交

通过 JSON 文件描述提交意图，一条命令完成分支切换、文件暂存、提交、切回的完整流程。

**步骤 1**：创建 `.gitdoc/commit.json`：
```json
{
  "branch": "dev",
  "message": "feat: add user authentication",
  "body": "- Added JWT validation\n- Added login endpoint",
  "files": ["src/auth.go", "src/middleware.go"],
  "create_branch": false
}
```

**`files` 字段选项**：
- 指定文件：`["src/main.go", "README.md"]`
- glob 通配：`["src/*.go", "internal/**/*.go"]`
- 全部文件：`["*"]`（等同 `git add -A`）
- 仅已暂存：`["staged"]`

**步骤 2**：预览（可选）：
```bash
gitdoc commit --dry-run              # → .gitdoc/commit-review.md
```

**步骤 3**：执行提交：
```bash
gitdoc commit                        # → .gitdoc/commit.md
gitdoc commit --spec path/to/spec.json  # 指定 spec 文件
```

> 如果 `branch` 不是当前分支，gitdoc 会自动 stash → 切换 → 提交 → 切回 → stash pop。

### merge - 声明式合并

通过 JSON 文件描述合并意图，自动处理分支切换和冲突检测。

**步骤 1**：创建 `.gitdoc/merge.json`：
```json
{
  "source": "backend-dev",
  "target": "dev",
  "message": "merge: integrate backend API module",
  "no_ff": true
}
```

**步骤 2**：预览（推荐）：
```bash
gitdoc merge --dry-run               # → .gitdoc/merge-review.md
```

预览报告包含：待合并的提交列表、变更统计、潜在冲突文件。

**步骤 3**：执行合并：
```bash
gitdoc merge                         # → .gitdoc/merge.md
gitdoc merge --spec path/to/spec.json
```

> 冲突时自动 abort 并输出冲突文件列表，不会留下半完成的合并状态。

### 全局选项（适用于所有命令）

| 选项 | 说明 |
|------|------|
| `--json` | 输出 JSON 格式（替代 Markdown） |
| `--stdout` | 打印到 stdout 而非写文件 |
| `--out FILE` | 自定义输出文件路径 |
| `--dir DIR` | 指定 git 仓库目录（默认当前目录） |

## 输出文件

所有输出默认写入**目标仓库根目录**的 `.gitdoc/` 下，每次运行覆盖同名文件：

| 命令 | 输出路径 |
|------|----------|
| `log` | `.gitdoc/log.md` |
| `diff` | `.gitdoc/diff.md` |
| `status` | `.gitdoc/status.md` |
| `show` | `.gitdoc/show.md` |
| `blame` | `.gitdoc/blame.md` |
| `branch` | `.gitdoc/branch.md` |
| `commit` | `.gitdoc/commit.md` |
| `commit --dry-run` | `.gitdoc/commit-review.md` |
| `merge` | `.gitdoc/merge.md` |
| `merge --dry-run` | `.gitdoc/merge-review.md` |

## 典型场景

### 代码审查前了解最近变更
```bash
<skill-path>/gitdoc log -n 10
# → 读取 view_file .gitdoc/log.md
```

### 准备提交时查看暂存内容
```bash
<skill-path>/gitdoc diff --staged
# → 读取 view_file .gitdoc/diff.md
```

### 查看分支状态
```bash
<skill-path>/gitdoc branch --all
# → 读取 view_file .gitdoc/branch.md
```

### 声明式提交完整流程
```bash
# 1. 写入 commit spec
# 2. 预览
<skill-path>/gitdoc commit --dry-run
# → 读取 view_file .gitdoc/commit-review.md 确认无误
# 3. 执行
<skill-path>/gitdoc commit
# → 读取 view_file .gitdoc/commit.md 查看结果
```

### 声明式合并完整流程
```bash
# 1. 写入 merge spec
# 2. 预览
<skill-path>/gitdoc merge --dry-run
# → 读取 view_file .gitdoc/merge-review.md 检查冲突
# 3. 执行
<skill-path>/gitdoc merge
# → 读取 view_file .gitdoc/merge.md 查看结果
```

### 了解某文件的修改历史
```bash
<skill-path>/gitdoc blame src/main.go
# → 读取 view_file .gitdoc/blame.md
```

## 前置要求
- 系统已安装 `git`
- `.gitdoc/` 目录建议加入项目 `.gitignore`
