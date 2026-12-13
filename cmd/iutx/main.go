package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// 版本信息
const Version = "v2026.12.13"
const Author = "ymc-github <yemiancheng1993@163.com> (https://github.com/ymc-github)"

const (
	chronyConf = "/etc/chrony/chrony.conf"
	localtime  = "/etc/localtime"
	zoneinfo   = "/usr/share/zoneinfo"
)

var usage = `Alpine 时区与 NTP 配置工具

概要
  {bin} 用于设置 Alpine 时区、同步硬件时钟、检查时间，
  并配置 chrony 使用阿里云 NTP 服务器。

用法
  {bin} --cmd <命令> [选项]
  {bin} help <命令>

命令
  tz/set                设置时区（安装 tzdata、创建软链）
  clock/sync            将系统时间同步到硬件时钟（hwclock --systohc）
  clock/show            显示系统时间与硬件时间
  ntp/chrony/enable     安装并启用 chrony（openrc + rc-update）
  ntp/aliyun/use        配置 chrony 使用阿里云 NTP 并重启
  all                   依次执行上述全部步骤（默认）

共用参数
  -c, --cmd                   要执行的命令               (默认: all)
      --timezone <tz>         时区（tz/set 与 all 用）   (默认: Asia/Shanghai)
      --dry-run               仅预览，不执行/不落盘
  -h, --help                  显示帮助
  -v, --version               显示版本
      --author                显示作者

示例
  # 设置时区为 Asia/Shanghai
  {bin} --cmd tz/set --timezone Asia/Shanghai

  # 显示系统与硬件时间
  {bin} --cmd clock/show

  # 启用 chrony 并使用阿里云 NTP
  {bin} --cmd ntp/chrony/enable
  {bin} --cmd ntp/aliyun/use

  # 全流程（先预览）
  {bin} --cmd all --dry-run
  {bin} --cmd all --timezone Asia/Shanghai

更多帮助
  {bin} help <命令>
  例如: {bin} help tz/set
`

var cmdUsages = map[string]string{
	"tz/set": `用法: {bin} --cmd tz/set --timezone <tz> [--dry-run]

功能：设置时区。
  1. apk add --no-cache tzdata
  2. mkdir -p /usr/share/zoneinfo/<area>
  3. ln -sf /usr/share/zoneinfo/<tz> /etc/localtime

适用参数：
  --timezone <tz>         时区，如 Asia/Shanghai（默认 Asia/Shanghai）
  --dry-run               仅打印命令，不实际执行

示例：
  {bin} --cmd tz/set --timezone Asia/Shanghai
  {bin} --cmd tz/set --timezone Asia/Shanghai --dry-run
`,

	"clock/sync": `用法: {bin} --cmd clock/sync [--dry-run]

功能：将系统时间同步到硬件时钟。
  hwclock --systohc

适用参数：
  --dry-run               仅打印命令，不实际执行

示例：
  {bin} --cmd clock/sync
`,

	"clock/show": `用法: {bin} --cmd clock/show

功能：显示系统时间与硬件时间。
  date
  hwclock -r

示例：
  {bin} --cmd clock/show
`,

	"ntp/chrony/enable": `用法: {bin} --cmd ntp/chrony/enable [--dry-run]

功能：安装并启用 chrony。
  1. apk add --no-cache openrc
  2. apk add --no-cache chrony
  3. rc-service chronyd start
  4. rc-update add chronyd

适用参数：
  --dry-run               仅打印命令，不实际执行

示例：
  {bin} --cmd ntp/chrony/enable
  {bin} --cmd ntp/chrony/enable --dry-run
`,

	"ntp/aliyun/use": `用法: {bin} --cmd ntp/aliyun/use [--dry-run]

功能：配置 chrony 使用阿里云 NTP 服务器并重启服务。
  sed -i 's/^pool.*/server ntp.aliyun.com iburst/' /etc/chrony/chrony.conf
  rc-service chronyd restart

适用参数：
  --dry-run               仅预览，不落盘、不执行

示例：
  {bin} --cmd ntp/aliyun/use
  {bin} --cmd ntp/aliyun/use --dry-run
`,

	"all": `用法: {bin} --cmd all [--timezone <tz>] [--dry-run]

功能：依次执行完整流程：
  tz/set -> clock/sync -> clock/show -> ntp/chrony/enable -> ntp/aliyun/use

适用参数：
  --timezone <tz>         时区（默认 Asia/Shanghai）
  --dry-run               仅预览，不执行/不落盘

示例：
  {bin} --cmd all
  {bin} --cmd all --timezone Asia/Shanghai --dry-run
`,
}

// binName 返回当前可执行文件名（去掉 .exe 后缀）
func binName() string {
	name := filepath.Base(os.Args[0])
	name = strings.TrimSuffix(name, ".exe")
	name = strings.TrimSuffix(name, ".EXE")
	if name == "" || name == "." || name == string(filepath.Separator) {
		return "iutx"
	}
	return name
}

func renderHelp(text string) string {
	return strings.ReplaceAll(text, "{bin}", binName())
}

func printCmdHelp(cmd string) {
	if cmd == "" {
		fmt.Fprintf(os.Stderr, renderHelp(usage))
		return
	}
	if text, ok := cmdUsages[cmd]; ok {
		fmt.Fprintf(os.Stderr, renderHelp(text))
		return
	}
	fmt.Fprintf(os.Stderr, "未知命令: %s\n\n", cmd)
	fmt.Fprintf(os.Stderr, renderHelp(usage))
}

func main() {
	if len(os.Args) >= 2 && os.Args[1] == "help" {
		if len(os.Args) >= 3 {
			printCmdHelp(os.Args[2])
		} else {
			printCmdHelp("")
		}
		return
	}

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, renderHelp(usage))
	}

	var (
		cmd      string
		timezone string
		dryRun   bool
		help     bool
		version  bool
		author   bool
	)

	flag.StringVar(&cmd, "c", "all", "")
	flag.StringVar(&cmd, "cmd", "all", "")
	flag.StringVar(&timezone, "timezone", "Asia/Shanghai", "")
	flag.BoolVar(&dryRun, "dry-run", false, "")
	flag.BoolVar(&help, "h", false, "")
	flag.BoolVar(&help, "help", false, "")
	flag.BoolVar(&version, "v", false, "")
	flag.BoolVar(&version, "version", false, "")
	flag.BoolVar(&author, "author", false, "")

	flag.Parse()

	if help || len(os.Args) == 1 {
		flag.Usage()
		return
	}
	if version {
		fmt.Println(Version)
		return
	}
	if author {
		fmt.Println(Author)
		return
	}

	runCommand(cmd, dryRun, timezone)
}

func runCommand(cmd string, dryRun bool, timezone string) {
	switch cmd {

	case "tz/set":
		setTimezone(dryRun, timezone)

	case "clock/sync":
		runExternal(dryRun, "hwclock", "--systohc")

	case "clock/show":
		fmt.Println("current system time:")
		runExternal(false, "date")
		fmt.Println("current hardware time:")
		runExternal(false, "hwclock", "-r")

	case "ntp/chrony/enable":
		useChrony(dryRun)

	case "ntp/aliyun/use":
		useAliyunNTP(dryRun)

	case "all":
		setTimezone(dryRun, timezone)
		runExternal(dryRun, "hwclock", "--systohc")
		fmt.Println("current system time:")
		runExternal(false, "date")
		fmt.Println("current hardware time:")
		runExternal(false, "hwclock", "-r")
		useChrony(dryRun)
		useAliyunNTP(dryRun)

	default:
		fmt.Printf("未知命令: %s\n\n", cmd)
		fmt.Fprintf(os.Stderr, renderHelp(usage))
	}
}

// ---------- 时区 ----------

// areaFromTimezone 取时区的第一段，如 Asia/Shanghai -> Asia
func areaFromTimezone(tz string) string {
	parts := strings.Split(tz, "/")
	if len(parts) < 2 {
		return ""
	}
	return parts[0]
}

func setTimezone(dryRun bool, timezone string) {
	if timezone == "" {
		fmt.Fprintln(os.Stderr, "错误: 时区不能为空")
		os.Exit(1)
	}
	area := areaFromTimezone(timezone)
	if area == "" {
		fmt.Fprintf(os.Stderr, "错误: 非法时区格式（应为 Area/City）: %s\n", timezone)
		os.Exit(1)
	}

	// 1) 安装 tzdata
	runExternal(dryRun, "apk", "add", "--no-cache", "tzdata")

	// 2) 创建 /usr/share/zoneinfo/<area>
	zoneAreaDir := filepath.Join(zoneinfo, area)
	fmt.Printf("$ mkdir -p %s\n", zoneAreaDir)
	if dryRun {
		fmt.Println("  (dry-run，未执行)")
	} else {
		if err := os.MkdirAll(zoneAreaDir, 0755); err != nil {
			fmt.Printf("创建目录失败: %v\n", err)
		}
	}

	// 3) 软链 /etc/localtime -> /usr/share/zoneinfo/<tz>
	zoneFile := filepath.Join(zoneinfo, timezone)
	fmt.Printf("$ ln -sf %s %s\n", zoneFile, localtime)
	if dryRun {
		fmt.Println("  (dry-run，未执行)")
		return
	}
	// 先删除旧链接，避免跨文件系统符号链接替换失败
	_ = os.Remove(localtime)
	if err := os.Symlink(zoneFile, localtime); err != nil {
		fmt.Printf("创建软链失败: %v\n", err)
	}
}

// ---------- chrony ----------

func useChrony(dryRun bool) {
	// 1) 安装 openrc
	runExternal(dryRun, "apk", "add", "--no-cache", "openrc")
	// 2) 安装 chrony
	runExternal(dryRun, "apk", "add", "--no-cache", "chrony")
	// 3) 启动 chronyd
	runExternal(dryRun, "rc-service", "chronyd", "start")
	// 4) 开机自启
	runExternal(dryRun, "rc-update", "add", "chronyd")
}

func useAliyunNTP(dryRun bool) {
	// sed -i 's/^pool.*/server ntp.aliyun.com iburst/' /etc/chrony/chrony.conf
	fmt.Printf("$ sed -i 's/^pool.*/server ntp.aliyun.com iburst/' %s\n", chronyConf)
	if dryRun {
		fmt.Println("  (dry-run，未执行)")
	} else {
		b, err := os.ReadFile(chronyConf)
		if err != nil {
			fmt.Printf("读取 %s 失败: %v\n", chronyConf, err)
		} else {
			lines := strings.Split(string(b), "\n")
			replaced := false
			for i, line := range lines {
				if strings.HasPrefix(strings.TrimSpace(line), "pool") {
					lines[i] = "server ntp.aliyun.com iburst"
					replaced = true
				}
			}
			if !replaced {
				// 没有 pool 行时追加
				lines = append(lines, "server ntp.aliyun.com iburst")
			}
			out := strings.Join(lines, "\n")
			if err := os.WriteFile(chronyConf, []byte(out), 0644); err != nil {
				fmt.Printf("写入 %s 失败: %v\n", chronyConf, err)
			}
		}
	}
	// 重启 chronyd
	runExternal(dryRun, "rc-service", "chronyd", "restart")
}

// ---------- 通用执行与解码 ----------

// decodeOutput 把外部命令输出转成 UTF-8。
// 兼容：UTF-16LE/BE(带或不带 BOM)、UTF-8(带或不带 BOM)。
func decodeOutput(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	if len(b) >= 2 && b[0] == 0xFF && b[1] == 0xFE {
		return decodeUTF16(b[2:], false)
	}
	if len(b) >= 2 && b[0] == 0xFE && b[1] == 0xFF {
		return decodeUTF16(b[2:], true)
	}
	if len(b) >= 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {
		return string(b[3:])
	}
	limit := len(b)
	if limit > 200 {
		limit = 200
	}
	zeros := 0
	for i := 0; i < limit; i++ {
		if b[i] == 0 {
			zeros++
		}
	}
	if limit >= 4 && zeros*100/limit > 25 {
		return decodeUTF16(b, false)
	}
	if utf8.Valid(b) {
		return string(b)
	}
	return string(b)
}

func decodeUTF16(b []byte, bigEndian bool) string {
	n := len(b) / 2
	u16 := make([]uint16, 0, n)
	for i := 0; i < n; i++ {
		if bigEndian {
			u16 = append(u16, uint16(b[2*i])<<8|uint16(b[2*i+1]))
		} else {
			u16 = append(u16, uint16(b[2*i])|uint16(b[2*i+1])<<8)
		}
	}
	return string(utf16.Decode(u16))
}

// runExternal 执行外部命令；dryRun 时只打印
func runExternal(dryRun bool, name string, args ...string) {
	fmt.Printf("$ %s %s\n", name, strings.Join(args, " "))
	if dryRun {
		fmt.Println("  (dry-run，未执行)")
		return
	}
	c := exec.Command(name, args...)
	c.Env = append(os.Environ(), "WSL_UTF8=1")
	out, err := c.CombinedOutput()
	if len(out) > 0 {
		fmt.Print(decodeOutput(out))
	}
	if err != nil {
		fmt.Printf("执行失败: %v\n", err)
	}
}