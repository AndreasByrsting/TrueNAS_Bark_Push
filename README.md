# TrueNAS Bark 消息推送网关

一个轻量级的HTTP服务，用于接收TrueNAS的Webhook消息并转发到Bark推送服务，实现TrueNAS系统通知的实时推送。

## 功能特性

- 接收TrueNAS Slack类型Webhook消息，转发至Bark推送服务
- 支持超时控制，避免请求卡死
- 请求日志记录，便于排查问题
- 单二进制文件，部署简单

## 工作原理

```
TrueNAS Slack Webhook -> 本服务 (/webhook) -> Bark API -> 您的iOS设备
```

## 环境要求

- Go 1.16+ (仅编译时需要)
- Linux操作系统 (x86_64/ARM64)
- iOS设备安装 [Bark](https://apps.apple.com/cn/app/bark-custom-notifications/id1403753865) App

## 配置修改

运行前，需要修改 `main.go` 中的常量配置：

```go
const (
    // Bark推送服务地址（默认无需修改）
    BarkBaseURL = "https://api.day.app"
    
    // 【必须修改】您的Bark推送密钥
    BarkKey     = "您的Bark密钥"
    
    // 【可选修改】消息推送标题
    BarkTitle   = "TrueNas消息推送"
    
    // 【可选修改】服务监听端口
    LessonPort  = 65005
)
```

### 配置项说明

| 配置项 | 说明 | 默认值 | 是否必须修改 |
|--------|------|--------|-------------|
| `BarkBaseURL` | Bark API地址 | https://api.day.app | 否 |
| `BarkKey` | Bark推送密钥（App中获取） | 无 | **是** |
| `BarkTitle` | 推送消息标题 | TrueNas消息推送 | 否 |
| `LessonPort` | 服务监听端口 | 65005 | 否 |

### 获取Bark密钥

1. 在iOS设备上安装 [Bark App](https://apps.apple.com/cn/app/bark-custom-notifications/id1403753865)
2. 打开Bark App
3. 复制显示的推送密钥（一串字符）
4. 替换代码中的 `BarkKey` 值

## 安装部署

### 1. 源码编译

```bash
# 克隆仓库
git clone https://github.com/yourusername/truenas-bark-gateway.git
cd truenas-bark-gateway

# 编译（Linux AMD64）
GOOS=linux GOARCH=amd64 go build -o truenas-bark-gateway main.go

# 或编译（Linux ARM64）
GOOS=linux GOARCH=arm64 go build -o truenas-bark-gateway main.go
```

### 2. 直接运行（测试）

```bash
./truenas-bark-gateway
```

### 3. 后台运行

```bash
# 创建日志目录
mkdir -p logs

# 后台运行
nohup ./truenas-bark-gateway > logs/gateway.log 2>&1 &

# 查看日志
tail -f logs/gateway.log
```

## Linux Systemd 服务配置（推荐）

### 1. 创建服务文件

创建 `/etc/systemd/system/truenas-bark-gateway.service`：

```ini
[Unit]
Description=TrueNAS Bark Message Gateway
After=network.target

[Service]
Type=simple
User=nobody
Group=nogroup
WorkingDirectory=/opt/truenas-bark-gateway
ExecStart=/opt/truenas-bark-gateway/truenas-bark-gateway
Restart=always
RestartSec=5
StartLimitInterval=0

[Install]
WantedBy=multi-user.target
```

### 2. 部署文件到系统

```bash
# 创建目录
sudo mkdir -p /opt/truenas-bark-gateway
sudo mkdir -p /opt/truenas-bark-gateway/logs

# 复制二进制文件
sudo cp truenas-bark-gateway /opt/truenas-bark-gateway/

# 设置执行权限
sudo chmod +x /opt/truenas-bark-gateway/truenas-bark-gateway
```

### 3. 启动并设置开机自启

```bash
# 重新加载systemd配置
sudo systemctl daemon-reload

# 启动服务
sudo systemctl start truenas-bark-gateway

# 设置开机自启
sudo systemctl enable truenas-bark-gateway

# 查看服务状态
sudo systemctl status truenas-bark-gateway

# 查看实时日志
sudo journalctl -u truenas-bark-gateway -f
```

### 4. 服务管理命令

```bash
# 启动
sudo systemctl start truenas-bark-gateway

# 停止
sudo systemctl stop truenas-bark-gateway

# 重启
sudo systemctl restart truenas-bark-gateway

# 查看状态
sudo systemctl status truenas-bark-gateway

# 查看最新100行日志
sudo journalctl -u truenas-bark-gateway -n 100

# 实时查看日志
sudo journalctl -u truenas-bark-gateway -f

# 禁用开机自启
sudo systemctl disable truenas-bark-gateway
```

## TrueNAS Slack Webhook 配置

本服务模拟Slack Webhook接口，接收TrueNAS的告警消息。

### 配置步骤

1. 登录TrueNAS Web管理界面
2. 进入 **System Settings → Alert Services**
3. 点击 **ADD** 创建新的告警服务
4. 配置如下：
   - **Type**: Slack
   - **Name**: Bark Gateway (可自定义)
   - **Webhook URL**: `http://127.0.0.1:65005/webhook` (如果服务部署在TrueNAS本机)
   - 或 `http://您的Linux服务器IP:65005/webhook` (如果部署在其他服务器)
   - **Timeout**: 10 (秒)
5. 点击 **SAVE** 保存配置

### 配置示例

```
Type: Slack
Name: Bark
Webhook URL: http://127.0.0.1:65005/webhook
Timeout: 10
```

### 测试配置

配置完成后，可以在TrueNAS中发送测试告警验证是否正常工作。

## API 接口

```
POST /webhook
```

请求体格式（Slack兼容格式）：
```json
{
  "text": "TrueNAS告警消息内容"
}
```

响应：
- `200 OK`: 推送成功
- `405 Method Not Allowed`: 非POST请求
- `500 Internal Server Error`: 转发失败

## 打包编译

### 编译脚本（推荐）

创建 `build.sh`：

```bash
#!/bin/bash

VERSION=${1:-"v1.0.0"}
BUILD_TIME=$(date +%Y-%m-%d_%H:%M:%S)
LDFLAGS="-X main.Version=$VERSION -X main.BuildTime=$BUILD_TIME"

echo "Building version: $VERSION"

# 创建输出目录
mkdir -p dist

# 编译 Linux AMD64
echo "Building for Linux AMD64..."
GOOS=linux GOARCH=amd64 go build -ldflags "$LDFLAGS" -o dist/truenas-bark-gateway-linux-amd64 main.go

# 编译 Linux ARM64
echo "Building for Linux ARM64..."
GOOS=linux GOARCH=arm64 go build -ldflags "$LDFLAGS" -o dist/truenas-bark-gateway-linux-arm64 main.go

# 生成压缩包
cd dist
tar -czf truenas-bark-gateway-${VERSION}-linux-amd64.tar.gz truenas-bark-gateway-linux-amd64
tar -czf truenas-bark-gateway-${VERSION}-linux-arm64.tar.gz truenas-bark-gateway-linux-arm64

# 生成校验和
sha256sum *.tar.gz > checksums.txt

cd ..
echo "Build complete!"
echo "Files in dist/ directory:"
ls -lh dist/
```

使用方式：
```bash
# 赋予执行权限
chmod +x build.sh

# 打包（指定版本号）
./build.sh v1.0.0
```

### 手动编译命令

```bash
# Linux AMD64 (Intel/AMD)
GOOS=linux GOARCH=amd64 go build -o truenas-bark-gateway-linux-amd64 main.go

# Linux ARM64 (树莓派/ARM服务器)
GOOS=linux GOARCH=arm64 go build -o truenas-bark-gateway-linux-arm64 main.go
```

## 日志示例

```
2024/01/15 10:30:15 Bark转发服务已启动，正在监听端口：65005
2024/01/15 10:30:20 收到消息：TrueNAS Pool usage is over 80%
2024/01/15 10:30:20 成功推送消息
2024/01/15 10:30:25 收到消息：Scrub task completed on pool tank
2024/01/15 10:30:25 成功推送消息
2024/01/15 10:30:30 收到消息：S.M.A.R.T. error detected on disk da0
2024/01/15 10:30:30 成功推送消息
```

## 防火墙配置

如果服务部署在TrueNAS以外的服务器，需要开放端口：

### firewalld (CentOS/RHEL)
```bash
sudo firewall-cmd --permanent --add-port=65005/tcp
sudo firewall-cmd --reload
```

### ufw (Ubuntu/Debian)
```bash
sudo ufw allow 65005/tcp
sudo ufw reload
```

### iptables
```bash
sudo iptables -A INPUT -p tcp --dport 65005 -j ACCEPT
sudo service iptables save
```

## 常见问题

### 1. 服务无法启动，端口被占用

```bash
# 检查端口是否被占用
sudo netstat -tunlp | grep 65005
sudo ss -tunlp | grep 65005

# 修改代码中的 LessonPort 为其他端口重新编译
```

### 2. Bark推送失败

- 检查 `BarkKey` 是否正确
- 确认iOS设备已安装Bark App并联网
- 测试网络是否能访问 `https://api.day.app`
  ```bash
  curl -I https://api.day.app
  ```
- 检查防火墙是否允许出站连接

### 3. TrueNAS无法连接服务

- 如果部署在TrueNAS本机，使用 `http://127.0.0.1:65005/webhook`
- 如果部署在其他服务器，确认IP地址和端口正确
- 检查防火墙是否开放端口：`65005`
  ```bash
  sudo firewall-cmd --list-ports  # firewalld
  sudo ufw status                  # ufw
  ```
- 确认服务监听地址为 `0.0.0.0`（默认已配置）
- 在Linux服务器上测试：
  ```bash
  curl -X POST http://localhost:65005/webhook -H "Content-Type: application/json" -d '{"text":"test"}'
  ```

### 4. 服务运行但收不到推送

- 查看服务日志：
  ```bash
  sudo journalctl -u truenas-bark-gateway -f
  ```
- 确认Bark App在iOS后台运行权限
- 检查iOS设备是否开启通知权限
- 检查TrueNAS告警是否触发

### 5. 如何更新服务

```bash
# 停止服务
sudo systemctl stop truenas-bark-gateway

# 备份旧版本
sudo mv /opt/truenas-bark-gateway/truenas-bark-gateway /opt/truenas-bark-gateway/truenas-bark-gateway.bak

# 复制新版本
sudo cp truenas-bark-gateway /opt/truenas-bark-gateway/

# 设置权限
sudo chmod +x /opt/truenas-bark-gateway/truenas-bark-gateway

# 启动服务
sudo systemctl start truenas-bark-gateway
```

## 安全建议

1. **网络隔离**：建议在内网部署，避免暴露到公网
2. **防火墙限制**：仅允许TrueNAS服务器IP访问
   ```bash
   sudo firewall-cmd --permanent --add-rich-rule='rule family="ipv4" source address="TrueNAS_IP" port protocol="tcp" port="65005" accept'
   sudo firewall-cmd --reload
   ```
3. **修改默认端口**：建议修改 `LessonPort` 为其他端口

## 卸载

```bash
# 停止并禁用服务
sudo systemctl stop truenas-bark-gateway
sudo systemctl disable truenas-bark-gateway

# 删除服务文件
sudo rm /etc/systemd/system/truenas-bark-gateway.service

# 重新加载systemd
sudo systemctl daemon-reload

# 删除程序文件
sudo rm -rf /opt/truenas-bark-gateway
```

## 许可证

MIT License

## 贡献

欢迎提交Issue和Pull Request
