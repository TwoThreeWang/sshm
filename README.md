# sshm

macOS SSH Config 终端管理工具。基于 Bubble Tea TUI 框架，支持增删改查 `~/.ssh/config`，一键打开 SSH 连接。

## 安装

```bash
go build -o sshm .
cp sshm /usr/local/bin/
```

## 使用

```bash
sshm
```

## 快捷键

| 按键 | 功能 |
|------|------|
| `↑/↓` `j/k` | 上下导航 |
| `/` | 搜索过滤 |
| `Enter` | 连接（新窗口） |
| `Shift+Enter` | 连接（当前终端） |
| `a` | 添加服务器 |
| `e` | 编辑选中服务器 |
| `d` | 删除选中服务器 |
| `q` | 退出 |

## 终端自动检测

按 `Enter` 连接时，自动检测当前使用的终端模拟器，在同款终端中打开新窗口。

| 终端 | 打开方式 |
|------|---------|
| Ghostty | `ghostty -e ssh host` |
| Tabby | `open -a Tabby --args -e ssh host` |
| iTerm2 | AppleScript 新建窗口 |
| Terminal.app | AppleScript 新建标签 |
| WezTerm | `wezterm cli spawn` |
| Kitty | `kitty --hold ssh host` |
| Alacritty | `alacritty -e ssh host` |

未识别的终端会降级尝试 Ghostty，失败则提示使用 `Shift+Enter` 在当前终端连接。

## 认证方式

### 密码登录

密码存储在 macOS 钥匙串（Keychain）中，安全加密。连接时自动复制到剪贴板，SSH 提示输入密码时直接 `Cmd+V` 粘贴，30 秒后自动清除剪贴板。

### 密钥登录

添加或编辑服务器时可选择两种方式：

- **已有密钥**：直接输入私钥文件路径（如 `~/.ssh/id_ed25519`）
- **创建新密钥**：引导式流程 — 选择密钥类型 → 自动生成密钥对 → 通过 `ssh-copy-id` 部署公钥到服务器 → 自动填入 IdentityFile

## 项目结构

```
sshm/
├── main.go
├── internal/
│   ├── sshconfig/parser.go   # SSH config 解析与写入
│   ├── keychain/keychain.go  # macOS 钥匙串密码存取
│   ├── sshkey/keygen.go      # 密钥生成 + ssh-copy-id 部署
│   ├── ghostty/connect.go    # 终端检测 + 连接
│   └── ui/
│       ├── app.go            # TUI 状态机
│       ├── keys.go           # 快捷键定义
│       └── styles.go         # 样式定义
```

## 依赖

- Go 1.22+
- [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- [Lip Gloss](https://github.com/charmbracelet/lipgloss)
- [ssh_config](https://github.com/kevinburke/ssh_config)
