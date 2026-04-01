#!/bin/bash
# TCP性能调优脚本 - 针对高速下载优化
# 需要root权限运行

if [ "$EUID" -ne 0 ]; then 
    echo "请使用sudo运行此脚本"
    exit 1
fi

echo "正在优化TCP参数以提升下载速度..."

# 核心网络缓冲区
sysctl -w net.core.rmem_max=134217728
sysctl -w net.core.wmem_max=134217728
sysctl -w net.core.netdev_max_backlog=65536
sysctl -w net.core.somaxconn=65535

# TCP内存设置 (最小 默认 最大)
sysctl -w net.ipv4.tcp_rmem="4096 87380 134217728"
sysctl -w net.ipv4.tcp_wmem="4096 65536 134217728"

# TCP性能优化
sysctl -w net.ipv4.tcp_window_scaling=1
sysctl -w net.ipv4.tcp_timestamps=1
sysctl -w net.ipv4.tcp_sack=1
sysctl -w net.ipv4.tcp_fack=1
sysctl -w net.ipv4.tcp_low_latency=1

# 启用BBR拥塞控制 (需要较新内核 4.9+)
if [ -f /proc/sys/net/ipv4/tcp_available_congestion_control ]; then
    if grep -q "bbr" /proc/sys/net/ipv4/tcp_available_congestion_control; then
        sysctl -w net.ipv4.tcp_congestion_control=bbr
        echo "已启用BBR拥塞控制算法"
    else
        echo "当前内核不支持BBR，使用cubic"
        sysctl -w net.ipv4.tcp_congestion_control=cubic
    fi
fi

# 端口范围和重用
sysctl -w net.ipv4.ip_local_port_range="1024 65535"
sysctl -w net.ipv4.tcp_tw_reuse=1

# 禁用反向路径过滤 (某些网络需要)
sysctl -w net.ipv4.conf.all.rp_filter=0

# 保存配置到/etc/sysctl.conf持久化
cat >> /etc/sysctl.conf << 'EOF'

# TCP性能优化配置 (由gozen添加)
net.core.rmem_max = 134217728
net.core.wmem_max = 134217728
net.core.netdev_max_backlog = 65536
net.core.somaxconn = 65535
net.ipv4.tcp_rmem = 4096 87380 134217728
net.ipv4.tcp_wmem = 4096 65536 134217728
net.ipv4.tcp_window_scaling = 1
net.ipv4.tcp_timestamps = 1
net.ipv4.tcp_sack = 1
net.ipv4.tcp_fack = 1
net.ipv4.tcp_low_latency = 1
net.ipv4.tcp_congestion_control = bbr
net.ipv4.ip_local_port_range = 1024 65535
net.ipv4.tcp_tw_reuse = 1
EOF

echo "TCP优化完成！建议重启系统以应用所有设置"
echo "当前TCP缓冲区设置:"
sysctl net.ipv4.tcp_rmem net.ipv4.tcp_wmem
