# nbd_news.py
import requests
from datetime import datetime


def get_latest_nbd_reping_news():
    """
    获取每日经济新闻「每经热评」栏目（column_id=1072）的最新一条文章
    返回: (title, publish_time_str, url, None)
    """
    url = "https://apiv2.nbd.com.cn/article_lists/column_article_lists.json"

    params = {
        "column_id": "1072",
        "app_key": "ae1bd0a8b32505a86c0b20187f5093ec",
        "app_version_name": "8.0.12",
        "timestamp": "1765354048",          # 2025-12-10 16:07:28 UTC+8
        "uuid": "DDA22E166C2841C447D38DCB84A224B1",
        "jid": "78ec90dd4a45c74d3b6a1a23f52d4939",
        "td": "13d1d88faa8b4d180089800e2523c92838",
        "channel": "nbd_apk"
    }

    headers = {
        "User-Agent": "okhttp/4.3.0",
        "Connection": "Keep-Alive",
        "Accept-Encoding": "gzip",
        "Authorization": "",  # 空值
    }

    try:
        resp = requests.get(url, headers=headers, params=params, timeout=10)
        resp.raise_for_status()
        data = resp.json()

        # 检查状态
        if data.get("status_code") != 1:
            print(f"[ERROR] API 返回非成功状态: {data.get('msg', 'Unknown error')}")
            return None

        articles = data.get("data", [])
        if not articles:
            return None

        latest = articles[0]

        title = latest.get("title", "")
        url = latest.get("share_url", "")

       

        return title, None, url, None

    except Exception as e:
        print(f"[ERROR] 获取每经热评失败: {e}")
        return None


if __name__ == "__main__":
    result = get_latest_nbd_reping_news()
    if result:
        title, pub_time, url, _ = result
        print(f"标题: {title}")
        if pub_time:
            print(f"发布时间: {pub_time}")
        print(f"链接: {url}")
    else:
        print("未获取到每经热评文章")