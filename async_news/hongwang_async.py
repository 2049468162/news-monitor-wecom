"""
红网新闻 - 异步版本
"""
import aiohttp
import asyncio
import json
from typing import Optional, Tuple

URL = "https://a.rednet.cn/dispatch"

HEADERS = {
    "User-Agent": "Dalvik/2.1.0 (Linux; U; Android 13; M2012K11AC Build/TKQ1.221114.001)",
    "Connection": "Keep-Alive",
    "Accept-Encoding": "gzip",
    "Content-Type": "application/json",
    "traceId": "2f598da180fa4ad7b6236c70f5ebdd1b",
    "bizOp": "queryIndividuationListNew",
    "bizType": "contentIndexDigest",
    "terminal": "3",
    "version": "14.5",
    "userid": "EWYCZpEDqvLvMhdqygXLAA==",
}

DATA = {
    "levelFlag": None,
    "datetime": None,
    "pageSize": 20,
    "siteId": 6,
    "channelId": 5153
}


async def get_latest_hongwang() -> Optional[Tuple[str, None, str, None]]:
    """
    异步获取红网新闻指定频道最新新闻
    返回: (title, None, url, None) 或 None
    """
    try:
        async with aiohttp.ClientSession() as session:
            async with session.post(URL, json=DATA, headers=HEADERS, timeout=aiohttp.ClientTimeout(total=10)) as resp:
                resp.raise_for_status()
                # 先读取文本，再手动解析JSON（避免Content-Type限制）
                text = await resp.text()
                result = json.loads(text)
                
                # 假设返回结构为 { "data": [ {...}, ... ] }
                news_list = result.get("data", {}).get("digestList", [])
                new = None
                for item in news_list:
                    if item.get("author") != '':
                        new = item
                        break
                
                if not new:
                    return None
                
                title = new.get("title")
                url = new.get("shareUrl")
                
                return title, None, url, None
    except Exception as e:
        print(f"[红网新闻] 获取失败: {e}")
        return None


if __name__ == "__main__":
    async def test():
        result = await get_latest_hongwang()
        if result:
            title, _, url, _ = result
            print(f"标题: {title}")
            print(f"链接: {url}")
        else:
            print("未获取到文章")
    
    asyncio.run(test())

