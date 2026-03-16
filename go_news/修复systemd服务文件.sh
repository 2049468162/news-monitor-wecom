#!/bin/bash

# 修复 systemd 服务文件脚本

echo "正在修复 news-monitor.service 文件..."

# 删除旧文件
sudo rm -f /etc/systemd/system/news-monitor.service

# 创建新的服务文件（确保格式正确）
sudo tee /etc/systemd/system/news-monitor.service > /dev/null << 'EOF'
[Unit]
Description=News Monitor Service
After=network.target

[Service]
Type=simple
User=root
WorkingDirectory=/root/go_news
ExecStart=/root/go_news/news_monitor
Restart=always
RestartSec=10
StandardOutput=append:/var/log/news-monitor.log
StandardError=append:/var/log/news-monitor-error.log

[Install]
WantedBy=multi-user.target
EOF

# 验证文件格式
echo ""
echo "验证服务文件格式..."
sudo systemd-analyze verify /etc/systemd/system/news-monitor.service

# 重新加载配置
echo ""
echo "重新加载 systemd 配置..."
sudo systemctl daemon-reload

# 启动服务
echo ""
echo "启动服务..."
sudo systemctl start news-monitor

# 设置开机自启
echo ""
echo "设置开机自启..."
sudo systemctl enable news-monitor

# 查看状态
echo ""
echo "服务状态："
sudo systemctl status news-monitor --no-pager

echo ""
echo "✅ 修复完成！"
echo ""
echo "常用命令："
echo "  查看状态: sudo systemctl status news-monitor"
echo "  查看日志: tail -f /var/log/news-monitor.log"
echo "  停止服务: sudo systemctl stop news-monitor"
echo "  重启服务: sudo systemctl restart news-monitor"



