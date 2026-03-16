#!/usr/bin/env python3
# -*- coding: utf-8 -*-
import json, requests
from typing import Optional, Tuple
from urllib.parse import quote

# ---------- 仅改动：把中文 percent-encode ----------
THEPAPER_HEADERS = {
    "User-Agent": "okhttp/3.14.9",
    "Accept-Encoding": "gzip",
    "Content-Type": "application/json; charset=utf-8",
    "wd-version": "11.0.4",
    "wd-version-code": "11040",
    "os": "Android",
    # 关键改动：把中文 urlencode
    "wd-ua": quote(
        "Dalvik/2.1.0 (Linux; U; Android 12; 2211133C Build/536e0e2.1) "
        "澎湃新闻/11.0.4",
        safe="()/,;: "
    ),
    "wd-token": "",
    "paper-device-id": "6A64C262A225E7AE03526CC5D1E5A40E",
    "build_id": "1",
    "wd-channel": "RY01",
    "update_mark": "1758244361.596666885",
    "userid": "",
    "network": "1",
    "sdk_int": "32",
    "gps-location": "",
    "wd-uuid": "6A64C262A225E7AE03526CC5D1E5A40E",
    "boot_mark": "34b18dbd-29c8-4417-ac2c-06e46d175e90",
    "osv": "32",
    "wd-system": "12",
    "package_name": "com.wondertek.paper",
    "wd-resolution": "1080*1920",
    "paper-client-type": "04",
    "wd-client-type": "04",
    "thepaper-timestamp": "1758244919430",
    "thepaper-sign": "FA45A89634D77F0983FF031748F07FD0",
    "piccardmode": "3",
}



def get_thepaper_shelun():
    THEPAPER_PAYLOAD = {"nodeId": "25444"}
    url = "https://app.thepaper.cn/appapi/contentapi/nodeCont/app/node/getContList"
    try:
        resp = requests.post(url, headers=THEPAPER_HEADERS, json=THEPAPER_PAYLOAD, timeout=10)
        resp.raise_for_status()
        data = resp.json()
        news = data["data"].get("pageInfo", {}).get("list", [])[0]
        id = news["contId"]
        title = news["name"]
        url = f"https://m.thepaper.cn/newsDetail_forward_{id}"
        return title, None, url, None
    except Exception as e:
        print(f"[thepaper] 抓取失败: {e}")
        return None

def get_thepaper_pppl():
    THEPAPER_PAYLOAD = {"nodeId": "27224"}
    url = "https://app.thepaper.cn/appapi/contentapi/nodeCont/app/node/getContList"
    try:
        resp = requests.post(url, headers=THEPAPER_HEADERS, json=THEPAPER_PAYLOAD, timeout=10)
        resp.raise_for_status()
        data = resp.json()
        news = data["data"].get("pageInfo", {}).get("list", [])[0]
        id = news["contId"]
        title = news["name"]
        url = f"https://m.thepaper.cn/newsDetail_forward_{id}"
        return title, None, url, None
    except Exception as e:
        print(f"[thepaper] 抓取失败: {e}")
        return None

def get_thepaper_zgzk():
    THEPAPER_PAYLOAD = {"nodeId": "25462"}
    url = "https://app.thepaper.cn/appapi/contentapi/nodeCont/app/node/getContList"
    try:
        resp = requests.post(url, headers=THEPAPER_HEADERS, json=THEPAPER_PAYLOAD, timeout=10)
        resp.raise_for_status()
        data = resp.json()
        news = data["data"].get("pageInfo", {}).get("list", [])[0]
        id = news["contId"]
        title = news["name"]
        url = f"https://m.thepaper.cn/newsDetail_forward_{id}"
        return title, None, url, None
    except Exception as e:
        print(f"[thepaper] 抓取失败: {e}")
        return None
def get_thepaper_zcjzs():
    THEPAPER_PAYLOAD = {"nodeId": "25491"}
    url = "https://app.thepaper.cn/appapi/contentapi/nodeCont/app/node/getContList"
    try:
        resp = requests.post(url, headers=THEPAPER_HEADERS, json=THEPAPER_PAYLOAD, timeout=10)
        resp.raise_for_status()
        data = resp.json()
        news = data["data"].get("pageInfo", {}).get("list", [])[0]
        id = news["contId"]
        title = news["name"]
        url = f"https://m.thepaper.cn/newsDetail_forward_{id}"
        return title, None, url, None
    except Exception as e:
        print(f"[thepaper] 抓取失败: {e}")
        return None
def get_thepaper_jjj():
    THEPAPER_PAYLOAD = {"nodeId": "25487"}
    url = "https://app.thepaper.cn/appapi/contentapi/nodeCont/app/node/getContList"
    try:
        resp = requests.post(url, headers=THEPAPER_HEADERS, json=THEPAPER_PAYLOAD, timeout=10)
        resp.raise_for_status()
        data = resp.json()
        news = data["data"].get("pageInfo", {}).get("list", [])[0]
        id = news["contId"]
        title = news["name"]
        url = f"https://m.thepaper.cn/newsDetail_forward_{id}"
        return title, None, url, None
    except Exception as e:
        print(f"[thepaper] 抓取失败: {e}")
        return None

def main():
    ret = get_thepaper_shelun()
    if ret:
        print("标题:", ret[0])
        print("链接:", ret[2])
    else:
        print("未获取到文章")
    ret = get_thepaper_pppl()
    if ret:
        print("标题:", ret[0])
        print("链接:", ret[2])
    else:
        print("未获取到文章")
    ret = get_thepaper_zgzk()
    if ret:
        print("标题:", ret[0])
        print("链接:", ret[2])
    else:
        print("未获取到文章")
    ret = get_thepaper_zcjzs()
    if ret:
        print("标题:", ret[0])
        print("链接:", ret[2])
    else:
        print("未获取到文章")
    ret = get_thepaper_jjj()
    if ret:
        print("标题:", ret[0])
        print("链接:", ret[2])
    else:
        print("未获取到文章")

if __name__ == "__main__":
    main()