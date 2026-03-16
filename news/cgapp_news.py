#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
一键抓取 川观新闻（cbgc）频道列表
curl → Python，所有参数全部带上
"""

import requests
import json
import time

# 1. 基本配置 ----------------------------------------------------------
URL = "https://cbgcapi.scol.com.cn/getList"

HEADERS = {
    "User-Agent": "covermedia-android",
    "Connection": "Keep-Alive",
    "Accept-Encoding": "gzip",
    "Content-Type": "application/x-www-form-urlencoded",
    "tenantId": "0",
    "fmio_token": "eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9.eyJ1aWQiOiI4OCIsInVuYW1lIjoicm10X2NiZ2MiLCJhcHBLZXkiOiJvYzdsVWg2dTVZU20yNW0iLCJhcHBTZWNyZXQiOiJhVFRxYUx3S2ZCVE4wa3IiLCJpYXQiOjE1OTUzMTkzNDV9.g-iLj5goj8NQVi1PykwqZ9J5FEeivA3pj6K6aU9_Z0k",
    "fmio_appid": "rmt_cbgc",
}

# 2. 17 个表单字段，一个不少 -------------------------------------------
# 把 json 载荷压成紧凑字符串，和安卓保持一致
JSON_PAYLOAD = json.dumps({
    "operation_type": 0,
    "city": "",
    "position": "",
    "page": 1,              # 翻页只需改这里
    "channel_type": 4,
    "channel_id": 692,      # 频道 ID 也可换
    "page_size": 20
}, separators=(',', ':'))

DATA = {
    "switch_suggest": "1",
    "data": JSON_PAYLOAD,
    "vno": "12.0.3",
    "sign": "6F63D90BBB9853F0931912BC9D1220E2",   # 若服务端做时效校验需重新计算
    "channel": "xiaomi_155",
    "client": "android",
    "teen_mode": "0",
    "app_vno": "12.0.3",
    "deviceid": "e67281f3-c044-3f02-922d-f5b991879f54-BOAF",
    "account": "82f357f4-2893-45be-9db1-00392c3110a0",
    "timestamp": "1763972347458",   # 实时抓包可换成 str(int(time.time()*1000))
    "token": "",                    # 空值也要留字段
}

# 3. 抓取函数 ----------------------------------------------------------
def fetch_cbgc_list():
    resp = requests.post(URL, headers=HEADERS, data=DATA, timeout=15)
    resp.raise_for_status()
    return resp.json()

# 4. 运行示例 ----------------------------------------------------------
if __name__ == "__main__":
    try:
        js = fetch_cbgc_list()
        lst = js["data"]["list"]
        if lst:
            first = lst[0]
            print("最新一条：")
            print("标题:", first["title"])
            print("链接:", first.get("share_url") or first["url"])
        else:
            print("本页无数据")
    except Exception as e:
        print("抓取失败 →", e)