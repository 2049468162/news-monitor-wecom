# cover_news.py
import requests
from datetime import datetime


def get_latest_cover():
    """
    获取封面新闻 subject_id=8749 的最新一条新闻
    返回: (title, publish_time_str, url, None)
    """
    url = "https://api.thecover.cn/getSubject"

    headers = {
        "User-Agent": "covermedia-android",
        "Connection": "Keep-Alive",
        "Accept-Encoding": "gzip",
        "Content-Type": "application/x-www-form-urlencoded",
        "tenantId": "0",
        "fmio_token": "",
        "fmio_appid": "",
    }

    # 注意：data 参数中的 'data' 字段本身是一个 JSON 字符串
    form_data = {
        "switch_suggest": "1",
        "data": '{"subject_id":8749,"page":1,"channel_type":5,"page_size":20}',
        "vno": "11.2.0",
        "sign": "995D0A7752680AF14012EA508051A36F",
        "channel": "xiaomiyingyongzhongxin_155",
        "client": "android",
        "teen_mode": "0",
        "app_vno": "11.2.0",
        "deviceid": "03042b83-575e-333e-a45b-2023bf9ec824-DSQD",
        "account": "f7e56551-3b6e-4e30-84c8-210b6b1000a4",
        "timestamp": "1765338262010",
        "token": "",  # 空值也要传
    }

    try:
        resp = requests.post(url, headers=headers, data=form_data, timeout=10)
        resp.raise_for_status()
        data = resp.json()

        # 根据你提供的 getSubject 文件内容，status=430 表示参数错误
        # 所以先检查状态
        if data.get("status") != 200:
            print(f"[ERROR] API 返回非成功状态: {data}")
            return None

        news_list = data.get("data", {}).get("list", [])
        if not news_list:
            return None

        latest = news_list[0]

        title = latest.get("title", "")
        url = latest.get("share_url", "") or latest.get("url", "")

        # 尝试解析发布时间（字段名可能为 pub_time、publish_time、ptime 等）
        pub_time_raw = latest.get("pub_time") or latest.get("publish_time") or latest.get("ptime")
        publish_time_str = None
        if pub_time_raw:
            # 假设是 Unix 毫秒时间戳（常见于此类 API）
            try:
                ts = int(pub_time_raw) / 1000
                publish_time_str = datetime.fromtimestamp(ts).strftime("%Y-%m-%d %H:%M:%S")
            except (ValueError, TypeError, OSError):
                # 如果不是时间戳，可能是字符串，直接保留
                publish_time_str = str(pub_time_raw)

        return title, publish_time_str, url, None

    except Exception as e:
        print(f"[ERROR] 获取封面新闻失败: {e}")
        return None


if __name__ == "__main__":
    result = get_latest_cover()
    if result:
        title, pub_time, url, _ = result
        print(f"标题: {title}")
        if pub_time:
            print(f"发布时间: {pub_time}")
        print(f"链接: {url}")
    else:
        print("未获取到封面新闻文章")