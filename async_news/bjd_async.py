"""
北京日报 - 异步版本
"""
import aiohttp
import asyncio
from typing import Optional, Tuple

URL = "https://xinwen.bjd.com.cn/columns/5b16573ae4b02a9fe2d558fb/pages/0/mini/stories.json"
HEADERS = {
    "User-Agent": "bei jing ri bao JSB",
    "Accept-Encoding": "gzip",
    "log-header": "I am the log request header.",
    "anonymtoken": (
        "eyJ1dWlkIjoiNjhiN2M1MThlNGIwM2U1OTBkNTBjOThmIiwibmlja25hbWUiOiJtZmtmZnciLC"
        "JpbWVpIjoiN2MyOTQzNjdlM2FhMDQxNiIsImNyZWF0ZWQiOjE3NTY4NzQwMDgwODh9"
    ),
    "app_key": "newsroom-cms",
    "app_secret": "fiipqFJ6SAcrlIs5yypz",
    "client-type": "app",
}


async def get_latest_bjd_ruiping(limit: int = 5) -> Optional[Tuple[str, None, str, None]]:
    """
    异步获取北京日报"锐评"栏目最新文章
    返回: (title, None, url, None) 或 None
    """
    try:
        async with aiohttp.ClientSession() as session:
            async with session.get(URL, headers=HEADERS, timeout=aiohttp.ClientTimeout(total=10)) as resp:
                resp.raise_for_status()
                data = await resp.json()
                
                stories = data.get("data", {}).get("storyList", [])[:limit]
                
                # 过滤"锐评"并按 updated 倒序
                ruiping = [
                    s for s in stories
                    if "锐评" in s.get("title", "")
                ]
                ruiping.sort(key=lambda s: s.get("updated", 0), reverse=True)
                
                if not ruiping:
                    return None
                
                item = ruiping[0]
                title = item["title"]
                url = item["url"]
                
                return title, None, url, None
    except Exception as e:
        print(f"[北京日报] 获取失败: {e}")
        return None


if __name__ == "__main__":
    async def test():
        result = await get_latest_bjd_ruiping()
        if result:
            title, _, url, _ = result
            print(f"标题: {title}")
            print(f"链接: {url}")
        else:
            print("未获取到含锐评的文章")
    
    asyncio.run(test())










