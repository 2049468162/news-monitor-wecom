"""
羊城晚报 - 异步版本
"""
import aiohttp
import asyncio
import json
from typing import Optional, Tuple

URL = (
    "https://6api.ycwb.com/app_if/getArticlesNew"
    "?columnId=110006&lastFileId=0&page=0&adv=1&typeScreen=0"
    "&subColId=110006&posionColumnID=0&appVersion=android9.5.1"
    "&curVersions=2&appID=1&siteId=2&longitude=0.0&latitude=0.0"
    "&device=f4ac0cc372ab13a6&deviceInfo=android12"
    "&timestamp=1756886757031&random=32643"
    "&signature=744d4eaa1c4924e4ffab0ab82346c721023a55f2e3d0a7d69d7220fbccb32f61"
)

HEADERS = {
    "User-Agent": "Dart/3.2 (dart:io)",
    "Accept-Encoding": "gzip",
    "fid": "751c9a59827c7e3baa51bf6b5767cd35ba05b4cf3068a7ad25a7d7d32d942a30",
}


async def get_latest_ycwb() -> Optional[Tuple[str, None, str, None]]:
    """
    异步获取羊城晚报 110006 栏目最新一条新闻
    返回: (title, None, url, None) 或 None
    """
    try:
        async with aiohttp.ClientSession() as session:
            async with session.get(URL, headers=HEADERS, timeout=aiohttp.ClientTimeout(total=10)) as resp:
                resp.raise_for_status()
                # 先读取文本，再手动解析JSON（避免Content-Type限制）
                text = await resp.text()
                data = json.loads(text)
                
                # 检查数据结构
                data_obj = data.get("data", {})
                if not data_obj:
                    print(f"[羊城晚报] 数据格式错误: 缺少data字段")
                    return None
                
                news_list = data_obj.get("list", [])
                if not news_list:
                    print(f"[羊城晚报] 数据格式错误: 列表为空")
                    return None
                
                # 查找colID=203468的文章
                for item in news_list:
                    # 尝试多种可能的字段名
                    col_id = item.get("colID") or item.get("colId") or item.get("columnId") or item.get("column_id")
                    if col_id == 203468 or col_id == "203468":
                        title = item.get("title", "")
                        url = item.get("url", "") or item.get("shareUrl", "")
                        if title and url:
                            return title, None, url, None
                
                # 如果没找到colID=203468，尝试返回第一条有效文章
                for item in news_list:
                    title = item.get("title", "")
                    url = item.get("url", "") or item.get("shareUrl", "")
                    if title and url:
                        # 调试信息：显示使用的字段
                        col_id = item.get("colID") or item.get("colId") or item.get("columnId") or item.get("column_id")
                        print(f"[羊城晚报] 未找到colID=203468，返回第一条文章，colID={col_id}")
                        return title, None, url, None
                
                # 如果所有文章都没有有效的标题和链接
                print(f"[羊城晚报] 列表中有{len(news_list)}条，但都没有有效的标题和链接")
                return None
    except json.JSONDecodeError as e:
        print(f"[羊城晚报] JSON解析失败: {e}")
        return None
    except Exception as e:
        print(f"[羊城晚报] 获取失败: {e}")
        return None


if __name__ == "__main__":
    async def test():
        result = await get_latest_ycwb()
        if result:
            title, _, url, _ = result
            print(f"标题: {title}")
            print(f"链接: {url}")
        else:
            print("未获取到文章")
    
    asyncio.run(test())

