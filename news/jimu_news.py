# pip install requests beautifulsoup4
import requests
from bs4 import BeautifulSoup
from datetime import datetime
import urllib3

urllib3.disable_warnings(urllib3.exceptions.InsecureRequestWarning)

# 模拟你提供的 curl 请求头
HEADERS = {
    "Accept": "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7",
    "Accept-Language": "zh-CN,zh;q=0.9",
    "Cache-Control": "max-age=0",
    "Connection": "keep-alive",
    "If-Modified-Since": "Fri, 19 Sep 2025 04:27:01 GMT",  # 可动态生成
    "If-None-Match": '"68ccdb95-9d6f"',
    "Sec-Fetch-Dest": "document",
    "Sec-Fetch-Mode": "navigate",
    "Sec-Fetch-Site": "same-origin",
    "Sec-Fetch-User": "?1",
    "Upgrade-Insecure-Requests": "1",
    "User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0.0.0 Safari/537.36 Edg/140.0.0.0",
    "sec-ch-ua": '"Chromium";v="140", "Not=A?Brand";v="24", "Microsoft Edge";v="140"',
    "sec-ch-ua-mobile": "?0",
    "sec-ch-ua-platform": '"Windows"',
}

URL = "https://www.ctdsb.net/c1715.html"

def get_latest_rm_sp_from_html():
    """
    模拟 curl 请求极目锐评页面，解析 HTML 获取最新文章信息
    返回: (title, desc, url, pub_time)
    """
    try:
        resp = requests.get(URL, headers=HEADERS, verify=False, timeout=10)
        resp.raise_for_status()
        resp.encoding = "utf-8"
        # 如果是 304，说明内容未更新
        if resp.status_code == 304:
            print("[极目锐评] 页面未更新 (304 Not Modified)")
            return None

        # 正常返回 200
        if resp.status_code != 200:
            print(f"[极目锐评] 请求失败: {resp.status_code}")
            return None

        # 使用 BeautifulSoup 解析 HTML
        soup = BeautifulSoup(resp.text, 'html.parser')

        # 查找最新文章列表（根据页面结构推测）
        # 极目锐评页面中，文章通常在 <div class="list"> 下的 <a> 标签中
        list_div = soup.select_one("div.content-list-container ul li:first-child")

        if not list_div:
            print("[极目锐评] 未找到文章列表")
            return None

        first_item = list_div.find("a")  # 第一个 a 标签通常是最新文章
        if not first_item:
            print("[极目锐评] 未找到文章链接")
            return None

        # 提取链接
        url = "https://www.ctdsb.net/"+first_item.get("href")
       
        title = first_item.get("title")

        return title, None, url, None

    except Exception as e:
        print(f"[极目锐评] 获取失败: {e}")
        return None


if __name__ == "__main__":
    result = get_latest_rm_sp_from_html()
    if result:
        title, desc, url, pub_time = result
        print("标题:", title)
        print("摘要:", desc)
        print("链接:", url)
        print("时间:", pub_time)
    else:
        print("抓取失败或页面未更新")