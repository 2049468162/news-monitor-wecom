"""
极目新闻 - 异步版本
"""
import aiohttp
import asyncio
import hashlib
import json
import time
from typing import Optional, Tuple


def gen_token(did: str, ts: str = None) -> str:
    """生成Token"""
    if ts is None:
        ts = str(int(time.time() * 1000))  # 13 位毫秒
    md5_1 = hashlib.md5(f"hbrb-app-amc${ts}".encode()).hexdigest()
    token = hashlib.md5(f"{did}${md5_1}${ts}".encode()).hexdigest()
    return token


URL = "https://yth.ctdsb.net/amc/client/listSpecialContentsByContentClassifyId"
PARAMS = {
    "contentClassifyId": 5817,
    "currentPage": 0,
    "pageSize": 20,
}


async def get_latest_ctdsb() -> Optional[Tuple[str, None, str, None]]:
    """
    异步获取极目新闻 5817 专栏最新一条新闻
    返回: (title, None, url, None) 或 None
    """
    try:
        ts = str(int(time.time() * 1000))
        token = gen_token("1fcd566c051246ae889fa56e500f5dcd", ts)
        headers = {
            "User-Agent": "Dalvik/2.1.0 (Linux; U; Android 13; M2012K11AC Build/TKQ1.221114.001)",
            "Connection": "Keep-Alive",
            "Accept-Encoding": "gzip",
            "requestTime": ts,
            "deviceId": "1fcd566c051246ae889fa56e500f5dcd",
            "token": token,
        }
        
        async with aiohttp.ClientSession() as session:
            async with session.get(URL, headers=headers, params=PARAMS, timeout=aiohttp.ClientTimeout(total=10)) as resp:
                resp.raise_for_status()
                # 先读取文本，再手动解析JSON（避免Content-Type限制）
                text = await resp.text()
                data = json.loads(text)
                
                # 第一层 data 是 list，最新一条在索引 0
                item = data["data"]["list"][0]
                title = item["title"]
                url = item.get("shareUrl") or item.get("url")
                return title, None, url, None
    except Exception as e:
        print(f"[极目新闻] 获取失败: {e}")
        return None


if __name__ == "__main__":
    async def test():
        result = await get_latest_ctdsb()
        if result:
            title, _, url, _ = result
            print(f"标题: {title}")
            print(f"链接: {url}")
        else:
            print("未获取到文章")
    
    asyncio.run(test())

