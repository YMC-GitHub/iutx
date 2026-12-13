# iutx

Alpine 时区与 NTP 配置工具。

`iutx` 用于设置 Alpine 时区、将系统时间同步到硬件时钟、查看当前时间、
安装并启用 `chrony`，以及配置 `chrony` 使用阿里云 NTP 服务器。

- 语言：Go（单 `main` 包）
- 平台：Alpine / Linux
- 二进制回退名：`iutx`

---

## 功能

- **设置时区** —— 安装 `tzdata`，创建 `/usr/share/zoneinfo/<area>`，
  并将 `/etc/localtime` 软链到 `/usr/share/zoneinfo/<tz>`
- **同步硬件时钟** —— `hwclock --systohc`
- **查看时间** —— 打印系统时间与硬件时间
- **启用 chrony** —— 安装 `openrc` + `chrony`，启动 `chronyd` 并注册开机自启
- **使用阿里云 NTP** —— 改写 `chrony.conf` 使用 `ntp.aliyun.com` 并重启 `chronyd`
- **一键全流程 `all`** —— 按顺序执行上述全部步骤
- **全面支持 dry-run** —— 预览命令，不执行、不写入

---

## 安装

```bash
# 从源码构建
go build -o iutx .

# 或安装到 $GOBIN / $GOPATH/bin
go install .
```

工具需在 Alpine（或兼容环境）中运行，依赖 `apk`、`rc-service`、`rc-update`
与 `hwclock`。

> **注意：** 安装软件包、写入 `/etc/localtime`、编辑
> `/etc/chrony/chrony.conf` 以及管理 `chronyd` 通常需要 root 权限，
> 请按需使用 `sudo`（或以 root 运行）。

---

## 用法

```
iutx --cmd <命令> [选项]
iutx help <命令>
```

### 命令

| 命令 | 说明 |
|---|---|
| `tz/set` | 设置时区（安装 `tzdata`、创建软链） |
| `clock/sync` | 将系统时间同步到硬件时钟（`hwclock --systohc`） |
| `clock/show` | 显示系统时间与硬件时间 |
| `ntp/chrony/enable` | 安装并启用 `chrony`（openrc + `rc-update`） |
| `ntp/aliyun/use` | 配置 `chrony` 使用阿里云 NTP 并重启 |
| `all` | 按顺序执行上述全部步骤（默认） |

### 共用参数

| 参数 | 说明 | 默认值 |
|---|---|---|
| `-c, --cmd <命令>` | 要执行的命令 | `all` |
| `--timezone <tz>` | 时区（`tz/set` 与 `all` 使用） | `Asia/Shanghai` |
| `--dry-run` | 仅预览，不执行、不写入 | `false` |
| `-h, --help` | 显示帮助 | — |
| `-v, --version` | 显示版本 | — |
| `--author` | 显示作者 | — |

---

## 示例

### 设置时区

```bash
# 设置为 Asia/Shanghai
iutx --cmd tz/set --timezone Asia/Shanghai

# 仅预览
iutx --cmd tz/set --timezone Asia/Shanghai --dry-run
```

### 查看当前时间

```bash
iutx --cmd clock/show
```

### 同步系统时间到硬件时钟

```bash
iutx --cmd clock/sync
```

### 启用 chrony

```bash
# 安装 openrc + chrony，启动并注册 chronyd
iutx --cmd ntp/chrony/enable

# 仅预览
iutx --cmd ntp/chrony/enable --dry-run
```

### 使用阿里云 NTP

```bash
# 改写 chrony.conf 使用 ntp.aliyun.com 并重启 chronyd
iutx --cmd ntp/aliyun/use

# 仅预览
iutx --cmd ntp/aliyun/use --dry-run
```

### 全流程

```bash
# tz/set -> clock/sync -> clock/show -> ntp/chrony/enable -> ntp/aliyun/use
iutx --cmd all

# 指定时区
iutx --cmd all --timezone Asia/Shanghai

# 仅预览
iutx --cmd all --dry-run
```

### 帮助与版本

```bash
# 总帮助
iutx help

# 命令级帮助
iutx help tz/set

# 版本
iutx --version

# 作者
iutx --author
```

---

## 行为细节

### `tz/set`

1. `apk add --no-cache tzdata`
2. `mkdir -p /usr/share/zoneinfo/<area>` —— `<area>` 为时区第一段
   （如 `Asia/Shanghai` 的 `Asia`）
3. `ln -sf /usr/share/zoneinfo/<tz> /etc/localtime`

时区必须为 `Area/City` 格式，否则工具打印错误并退出。若 `/etc/localtime`
已存在，会先删除再创建新的软链。

### `clock/sync`

执行：

```bash
hwclock --systohc
```

### `clock/show`

执行：

```bash
date
hwclock -r
```

### `ntp/chrony/enable`

依次执行：

```bash
apk add --no-cache openrc
apk add --no-cache chrony
rc-service chronyd start
rc-update add chronyd
```

### `ntp/aliyun/use`

工具读取 `/etc/chrony/chrony.conf`，将所有以 `pool` 开头的行替换为：

```
server ntp.aliyun.com iburst
```

若无 `pool` 行，则追加该行。随后重启服务：

```bash
rc-service chronyd restart
```

等价于：

```sh
sed -i 's/^pool.*/server ntp.aliyun.com iburst/' /etc/chrony/chrony.conf
rc-service chronyd restart
```

### `all`

按顺序执行完整流程：

```
tz/set -> clock/sync -> clock/show -> ntp/chrony/enable -> ntp/aliyun/use
```

### `--dry-run`

在 `--dry-run` 模式下：

- 不安装任何软件包；
- 不创建目录；
- 不创建或删除软链；
- 不写入任何文件（包括 `chrony.conf`）；
- 不启动、注册或重启任何服务；
- 仅打印命令供预览。

---

## 退出码

| 退出码 | 含义 |
|---|---|
| `0` | 成功 |
| `1` | 参数非法（如时区为空，或时区非 `Area/City` 格式） |

单条命令失败（例如权限不足导致 `apk add` 失败）会就地打印，
但不一定中断整体流程。

---

## 版本

`v2026.12.13`

## 作者

ymc-github <yemiancheng1993@163.com> (https://github.com/ymc-github)

---

## 说明

- 面向 Alpine / Linux。安装软件包、写入 `/etc/localtime`、编辑
  `/etc/chrony/chrony.conf` 以及管理 `chronyd` 通常需要 root 权限。
- `--dry-run` 会打印命令与目标路径，但**不会**安装软件包、创建目录或软链、
  写入文件，也**不会**管理服务。
- 内置 UTF-16 输出解码以兼容 Windows 风格工具；Alpine 命令通常输出 UTF-8。