# hongwang_news.py
import requests
import time
from datetime import datetime

def get_latest_hongwang():
    """
    爬取红网（Rednet）指定频道最新新闻
    对应 curl 命令：
    curl -X POST 'https://a.rednet.cn/dispatch' \
         -H 'bizOp: queryIndividuationListNew' \
         -H 'bizType: contentIndexDigest' \
         ... \
         -d '{"siteId":6,"channelId":5153,"pageSize":20}'
    返回格式: (title, None, url, publish_time)
    """
    url = "https://a.rednet.cn/dispatch"
    
    headers = {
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
        # 注意：Cookie 可为空，requests 会自动处理
    }

    data = {
        "levelFlag": None,
        "datetime": None,
        "pageSize": 20,
        "siteId": 6,
        "channelId": 5153
    }

    try:
        resp = requests.post(url, json=data, headers=headers, timeout=10)
        resp.raise_for_status()
        result = resp.json()

        # 假设返回结构为 { "data": [ {...}, ... ] }
        news_list = result.get("data", []).get("digestList", [])
        new = None
        for item in news_list:
            if item.get("author") != '':
                new = item
                break
        if not news_list:
            raise ValueError("返回数据中无新闻列表")

        # 取第一条（最新）


        title = new.get("title") 
        url = new.get("shareUrl")
        
      

        return title, None, url, None

    except Exception as e:
        # 可选：记录日志
        raise RuntimeError(f"红网新闻抓取失败: {e}")

# 测试用
if __name__ == "__main__":
    try:
        title, _, url, pt = get_latest_hongwang()
        print(f"标题: {title}")
        print(f"链接: {url}")
    except Exception as e:
        print("错误:", e)