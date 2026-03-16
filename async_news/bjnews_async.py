"""
新京报 - 异步版本
"""
import aiohttp
import asyncio
from typing import Optional, Tuple

URL = "https://api.bjnews.com.cn/api/v101/news/column_news.php"
PARAMS = {
    "page": 1,
    "column_id": 502,
    "time": 1763359959,
    "sign": "e7e606d1f5ca35787e34535c35861379",
}

HEADERS = {
    "User-Agent": "TheBeijingNewsApp/5.5.0 (Android 13; Redmi M2012K11AC)",
    "Connection": "Keep-Alive",
    "Accept-Encoding": "gzip",
    "url_name": "base",
    "x-client-id": "bdf0f2e7e3069ac4",
    "version": "v219",
    "channel": "bjnews_app",
}


async def get_latest_column_502() -> Optional[Tuple[str, None, str, None]]:
    """
    异步获取新京报栏目 502 最新一条新闻
    返回: (title, None, url, None) 或 None
    """
    try:
        async with aiohttp.ClientSession() as session:
            async with session.get(URL, headers=HEADERS, params=PARAMS, timeout=aiohttp.ClientTimeout(total=10)) as resp:
                resp.raise_for_status()
                data = await resp.json()
                
                # 第一层 data 是 list，最新一条在索引 0
                item = data["data"][0]["row"]
                title = item["title"]
                url = "https://www.bjnews.com.cn/detail/" + item["uuid"] + ".html"
                return title, None, url, None
    except Exception as e:
        print(f"[新京报] 获取失败: {e}")
        return None


if __name__ == "__main__":
    async def test():
        result = await get_latest_column_502()
        if result:
            title, _, url, _ = result
            print(f"标题: {title}")
            print(f"链接: {url}")
        else:
            print("未获取到文章")
    
    asyncio.run(test())










