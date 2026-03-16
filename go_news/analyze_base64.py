#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
分析base64字符串，查找时间信息
"""
import base64
import struct
from datetime import datetime
import re
import json

# Base64字符串
base64_str = "ct9rjgDPvXCdOrlNU5QLKKV+S1ANld45SnQinlgvLMiGn+m8zUmDZgDzHVHlPj/JCToaQZuRw2C8Th2qg116M5zDQke6ll3KInNkS+Alpw1kw5t8ieVd7nFhEuUEeuyPsAwYvGv1IMNagDVet2w0v95jCKj1R5YzPUe/UzVwb0BKHTp607bM0mGbJg80EwaFliWcfknPgcOkhD5yyqHbDxwZPG9z5oiYePFVxuDBXxdjq7vo+lFDut/LbDW07Yia4RTv7JwFdl8EMeqI3dD/zjwlquLdfEv0l46wz7e2tiOFWU7ZWcruXEK17IIZQdauA8ZxYT4dPLJNsRMxN69rT3k2UaPf"
print(base64_str)
print("=" * 60)
print("Base64字符串分析")
print("=" * 60)

# 1. 解码base64
try:
    data = base64.b64decode(base64_str)
    print(f"\n1. 解码成功")
    print(f"   数据长度: {len(data)} 字节")
except Exception as e:
    print(f"解码失败: {e}")
    exit(1)

# 2. 显示原始字节（前100字节）
print(f"\n2. 原始字节（前100字节）:")
print(f"   Hex: {data[:100].hex()}")
print(f"   前50字节: {[hex(b) for b in data[:50]]}")

# 3. 尝试作为UTF-8解码
print(f"\n3. 尝试UTF-8解码:")
try:
    text = data.decode('utf-8', errors='ignore')
    print(text)
    print(f"   成功解码为UTF-8")
    print(f"   内容预览: {text[:200]}")
    
    # 查找时间相关关键词
    if any(keyword in text.lower() for keyword in ['time', 'timestamp', 'date', '时间', '时间戳']):
        print(f"   ✓ 发现时间相关关键词")
    
    # 查找时间戳格式（10-13位数字）
    timestamps = re.findall(r'\b\d{10,13}\b', text)
    if timestamps:
        print(f"   ✓ 发现可能的Unix时间戳: {timestamps[:5]}")
        for ts_str in timestamps[:5]:
            try:
                ts = int(ts_str)
                if len(ts_str) == 10:  # 秒级时间戳
                    dt = datetime.fromtimestamp(ts)
                    print(f"      {ts} = {dt}")
                elif len(ts_str) == 13:  # 毫秒级时间戳
                    dt = datetime.fromtimestamp(ts / 1000)
                    print(f"      {ts} = {dt}")
            except:
                pass
except Exception as e:
    print(f"   UTF-8解码失败: {e}")

# 4. 尝试查找二进制时间戳
print(f"\n4. 查找二进制时间戳:")

# 查找32位Unix时间戳（秒）
found_timestamps = []
for i in range(0, len(data) - 4, 1):
    try:
        # 大端序
        ts_big = struct.unpack('>I', data[i:i+4])[0]
        if 1000000000 < ts_big < 2000000000:  # 2001-2033年
            dt = datetime.fromtimestamp(ts_big)
            found_timestamps.append((i, ts_big, dt, 'big-endian 32-bit'))
        
        # 小端序
        ts_little = struct.unpack('<I', data[i:i+4])[0]
        if 1000000000 < ts_little < 2000000000:
            dt = datetime.fromtimestamp(ts_little)
            found_timestamps.append((i, ts_little, dt, 'little-endian 32-bit'))
    except:
        pass

# 查找64位时间戳（毫秒）
for i in range(0, len(data) - 8, 1):
    try:
        # 大端序
        ts_big = struct.unpack('>Q', data[i:i+8])[0]
        if 1000000000000 < ts_big < 2000000000000:  # 毫秒级
            dt = datetime.fromtimestamp(ts_big / 1000)
            found_timestamps.append((i, ts_big, dt, 'big-endian 64-bit (ms)'))
        
        # 小端序
        ts_little = struct.unpack('<Q', data[i:i+8])[0]
        if 1000000000000 < ts_little < 2000000000:
            dt = datetime.fromtimestamp(ts_little / 1000)
            found_timestamps.append((i, ts_little, dt, 'little-endian 64-bit (ms)'))
    except:
        pass

if found_timestamps:
    print(f"   ✓ 发现 {len(found_timestamps)} 个可能的时间戳:")
    for offset, ts, dt, desc in found_timestamps[:10]:  # 只显示前10个
        print(f"      偏移 {offset}: {ts} = {dt} ({desc})")
else:
    print(f"   ✗ 未发现明显的Unix时间戳")

# 5. 尝试解析为JSON
print(f"\n5. 尝试JSON解析:")
try:
    json_data = json.loads(data.decode('utf-8', errors='ignore'))
    print(f"   ✓ 成功解析为JSON")
    print(f"   内容: {json.dumps(json_data, indent=2, ensure_ascii=False)[:500]}")
    
    # 递归查找时间字段
    def find_time_fields(obj, path=""):
        results = []
        if isinstance(obj, dict):
            for key, value in obj.items():
                new_path = f"{path}.{key}" if path else key
                if 'time' in key.lower() or 'timestamp' in key.lower() or 'date' in key.lower():
                    results.append((new_path, value))
                results.extend(find_time_fields(value, new_path))
        elif isinstance(obj, list):
            for i, item in enumerate(obj):
                results.extend(find_time_fields(item, f"{path}[{i}]"))
        return results
    
    time_fields = find_time_fields(json_data)
    if time_fields:
        print(f"   ✓ 发现时间相关字段:")
        for path, value in time_fields:
            print(f"      {path}: {value}")
except Exception as e:
    print(f"   JSON解析失败: {e}")

# 6. 尝试查找其他时间格式
print(f"\n6. 查找其他时间格式:")
text = data.decode('utf-8', errors='ignore')

# ISO 8601格式
iso_pattern = r'\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}'
iso_dates = re.findall(iso_pattern, text)
if iso_dates:
    print(f"   ✓ 发现ISO 8601格式日期: {iso_dates[:5]}")

# 常见日期格式
date_patterns = [
    r'\d{4}/\d{2}/\d{2}',
    r'\d{2}-\d{2}-\d{4}',
    r'\d{4}\d{2}\d{2}',
]
for pattern in date_patterns:
    matches = re.findall(pattern, text)
    if matches:
        print(f"   ✓ 发现日期格式 ({pattern}): {matches[:5]}")

print("\n" + "=" * 60)
print("分析完成")
print("=" * 60)

