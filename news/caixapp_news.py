#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
财新 App 频道 10（要闻）最新一条抓取
运行：python caixin.py
"""
import requests
from typing import Optional, Tuple

# ---------- 与 curl 100% 一致 ----------
CAIXIN_HEADERS = {
    "User-Agent": (
        "CaixinV5/8.4.9/caixin(Mozilla/5.0 (Linux; Android 12; 2211133C Build/V417IR; wv) "
        "AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/101.0.4951.61 Mobile Safari/537.36)"
    ),
    "Accept-Encoding": "gzip",
    "cache-control": "no-cache",
    # 把 \n 全部删除，其余保持不动
    # "appinfo": (
    #     "75SU0e5TW70ugVp5mIai9L8zWDKDvpxi27/8clVkOsbyKMfa+vKHFx4anYyBwfKj9g9hsLOJosFw"
    #     "mYZGNsV+9O/5y2+EKbz0URt9s5eJtNiXUhLqBn+u3tVUnulKHBlxdEG66qOwpKln45H+z1LuAp89"
    #     "4/G76vmzpsOGTVVI/zZA7unKzsjfyY67+09CWR44FiwSkiYi3cxZSOlpLHytIR7xqnkEif194hMd"
    #     "9OhPg6BJrdWDunzHERSZBjCTLQXZRoXYB0BurYwvXlui2UPJUqHGaX3Jx0Esja3ak6/XBRSH09Vh"
    #     "YyXjv3anrHV95uYNgP0WNAXpLCRCq4Eg9mIG9DYy24ATgcl1"
    # ),
}

# 固定查询串（time 和 sign 可复用 24h，过期换新的即可）
# CAIXIN_PARAMS = {
#     "time": 1694505600,      # 换成当天抓包拿到的 time
#     "sign": "abcd1234abcd1234abcd1234abcd1234",  # 换成当天抓包拿到的 sign
# }


def get_caixin_gd() :
    """
    返回最新一条 (标题, 链接)
    """
    url = "https://mappv5.caixin.com/channelv5/list_10_20_1.json"
    try:
        resp = requests.get(
            url,
            headers=CAIXIN_HEADERS,
            timeout=10,
        )
        resp.raise_for_status()
        news = resp.json().get("data", {}).get("list",[])[0]
        return news["title"],None, news["web_url"],None
    except Exception as e:
        print(f"[caixin] 抓取失败: {e}")
        return None


def get_caixin_zj() :
    """
    返回最新一条 (标题, 链接)
    """
    url = "https://mappv5.caixin.com/channelv5/list_6_20_1.json"
    try:
        resp = requests.get(
            url,
            headers=CAIXIN_HEADERS,
            timeout=10,
        )
        resp.raise_for_status()
        news = resp.json().get("data", {}).get("list",[])[0]
        return news["title"],None, news["web_url"],None
    except Exception as e:
        print(f"[caixin] 抓取失败: {e}")
        return None
def get_caixin_jr() :
    """
    返回最新一条 (标题, 链接)
    """
    url = "https://mappv5.caixin.com/channelv5/list_11_20_1.json"
    try:
        resp = requests.get(
            url,
            headers=CAIXIN_HEADERS,
            timeout=10,
        )
        resp.raise_for_status()
        news = resp.json().get("data", {}).get("list",[])[0]
        return news["title"],None, news["web_url"],None
    except Exception as e:
        print(f"[caixin] 抓取失败: {e}")
        return None

def get_caixin_ms() :
    """
    返回最新一条 (标题, 链接)
    """
    url = "https://mappv5.caixin.com/channelv5/list_313_20_1.json"
    try:
        resp = requests.get(
            url,
            headers=CAIXIN_HEADERS,
            timeout=10,
        )
        resp.raise_for_status()
        news = resp.json().get("data", {}).get("list",[])[0]
        return news["title"],None, news["web_url"],None
    except Exception as e:
        print(f"[caixin] 抓取失败: {e}")
        return None
def get_caixin_sj() :
    """
    返回最新一条 (标题, 链接)
    """
    url = "https://mappv5.caixin.com/channelv5/list_5_20_1.json"
    try:
        resp = requests.get(
            url,
            headers=CAIXIN_HEADERS,
            timeout=10,
        )
        resp.raise_for_status()
        news = resp.json().get("data", {}).get("list",[])[0]
        return news["title"],None, news["web_url"],None
    except Exception as e:
        print(f"[caixin] 抓取失败: {e}")
        return None

def get_caixin_jk() :
    """
    返回最新一条 (标题, 链接)
    """
    url = "https://mappv5.caixin.com/channelv5/list_312_20_1.json"
    try:
        resp = requests.get(
            url,
            headers=CAIXIN_HEADERS,
            timeout=10,
        )
        resp.raise_for_status()
        news = resp.json().get("data", {}).get("list",[])[0]
        return news["title"],None, news["web_url"],None
    except Exception as e:
        print(f"[caixin] 抓取失败: {e}")
        return None

def get_caixin_hk() :
    """
    返回最新一条 (标题, 链接)
    """
    url = "https://mappv5.caixin.com/channelv5/list_246_20_1.json"
    try:
        resp = requests.get(
            url,
            headers=CAIXIN_HEADERS,
            timeout=10,
        )
        resp.raise_for_status()
        news = resp.json().get("data", {}).get("list",[])[0]
        return news["title"],None, news["web_url"],None
    except Exception as e:
        print(f"[caixin] 抓取失败: {e}")
        return None


def get_caixin_kj() :
    """
    返回最新一条 (标题, 链接)
    """
    url = "https://mappv5.caixin.com/channelv5/list_307_20_1.json"
    try:
        resp = requests.get(
            url,
            headers=CAIXIN_HEADERS,
            timeout=10,
        )
        resp.raise_for_status()
        news = resp.json().get("data", {}).get("list",[])[0]
        return news["title"],None, news["web_url"],None
    except Exception as e:
        print(f"[caixin] 抓取失败: {e}")
        return None
def get_caixin_sy() :
    """
    返回最新一条 (标题, 链接)
    """
    url = "https://mappv5.caixin.com/index_page_v5/index_page_1.json"
    try:
        resp = requests.get(
            url,
            headers=CAIXIN_HEADERS,
            timeout=10,
        )
        resp.raise_for_status()
        news = resp.json().get("data", {}).get("list",[])
        latest_item = None
        latest_time = None
        for item in news:
            if latest_time is None or item["time"] > latest_time:
                latest_item = item
                latest_time = item["time"]
        title = latest_item["title"]
        url = "https://mappsv5.caixin.com/articlev5/" + str(latest_item["id"])[-4:] + "/" + str(latest_item["id"]) + ".html"
        return title,None, url,None
    except Exception as e:
        print(f"[caixin] 抓取失败: {e}")
        return None
def main():
    # ret = get_caixin_gd()
    # if ret:
    #     title,_, share_url,_ = ret
    #     print("标题:", title)
    #     print("链接:", share_url)
    # else:
    #     print("未获取到文章")
    # ret = get_caixin_zj()
    # if ret:
    #     title,_, share_url,_ = ret
    #     print("标题:", title)
    #     print("链接:", share_url)
    # else:
    #     print("未获取到文章")
    # ret = get_caixin_sy()
    # if ret:
    #     title,_, share_url,_ = ret
    #     print("标题:", title)
    #     print("链接:", share_url)
    # else:
    #     print("未获取到文章")
    # ret = get_caixin_jr()
    # if ret:
    #     title,_, share_url,_ = ret
    #     print("标题:", title)
    #     print("链接:", share_url)
    # else:
    #     print("未获取到文章")
    # ret=get_caixin_ms()
    # if ret:
    #     title,_, share_url,_ = ret
    #     print("标题:", title)
    #     print("链接:", share_url)
    # else:
    #     print("未获取到文章")
    ret=get_caixin_kj()
    if ret:
        title,_, share_url,_ = ret
        print("标题:", title)
        print("链接:", share_url)
    else:
        print("未获取到文章")

if __name__ == "__main__":
    main()