#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
北新京（新京报）App  栏目 503（北京新闻）最新一条抓取
运行：python bjnews.py
"""
import requests
from typing import Optional, Tuple

# ---------- 与 curl 100% 一致 ----------
BJNEWS_HEADERS = {
    "User-Agent": "okhttp/4.5.0",
    "Connection": "Keep-Alive",
    "Accept-Encoding": "gzip",
    "url_name": "base",
    "x-client-id": "572c81b413a44847",
    "auth-token": (
        "35FN1ljpyLgWcLAFDn0wt7d0VAde+KXymsNNNR7upVgg5t8IY6XSy5717Re+eCb81sOaa11M6IPA5fApD0Ij"
        "+XjbSLvfiy3v7IemHFaUfsEpCgAyX3XHyc3Eix6N6VPDWWiOXZwqzIxudwTwQNN7vo2KAfks3JvlDQjDE9vRKUZ00gb4v3CdfQ/RI83c1G3IJAbyPC8LYdZHf9YqO1thjmi/0vaq+DLkyZf0wcM13ap1tPTs3lCZXnxZD/LVhdt3"
    ),
    "version": "v218",
    "channel": "bjnews_app",
}

# 固定查询串（time 和 sign 可复用 24h，过期换新的即可）
BJNEWS_PARAMS = {
    "page": 1,
    "column_id": 503,          # 503=北京新闻，想抓别的换 ID 即可
    "time": 1757213810,
    "sign": "6abd16d579dddb7eb55d5125034e15f6",
}
SL_PARAMS = {
    "page": 1,
    "column_id": 501,          # 503=北京新闻，想抓别的换 ID 即可
    "time": 1757213810,
    "sign": "6abd16d579dddb7eb55d5125034e15f6",
}

def get_bjnews_latest() -> Optional[Tuple[str, str]]:
    """
    返回最新一条 (标题, 链接)
    """
    url = "https://api.bjnews.com.cn/api/v101/news/column_news.php"
    try:
        resp = requests.get(
            url,
            headers=BJNEWS_HEADERS,
            params=BJNEWS_PARAMS,
            timeout=10,
        )
        resp.raise_for_status()
        news = resp.json()["data"][0].get("row", {})
        return news["title"], news["uuid"]
    except Exception as e:
        print(f"[bjnews] 抓取失败: {e}")
        return None
def get_bjnews_sl() -> Optional[Tuple[str, str]]:
    """
    返回最新一条 (标题, 链接)
    """
    url = "https://api.bjnews.com.cn/api/v101/news/column_news.php"
    try:
        resp = requests.get(
            url,
            headers=BJNEWS_HEADERS,
            params=SL_PARAMS,
            timeout=10,
        )
        resp.raise_for_status()
        news = resp.json()["data"][0].get("row", {})
        return news["title"], news["uuid"]
    except Exception as e:
        print(f"[bjnews] 抓取失败: {e}")
        return None

def main():
    ret = get_bjnews_sl()
    if ret:
        title, share_url = ret
        print("标题:", title)
        print("链接:", share_url)
    else:
        print("未获取到文章")


if __name__ == "__main__":
    main()