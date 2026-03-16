# hbrb_donghu_kuaiyu.py
import requests
from datetime import datetime


def get_latest_hbrb_donghu_kuaiyu():
    """
    搜索湖北日报「东湖快语」的最新文章
    返回: (title, publish_time_str, url, None)
    """
    url = "https://hbrbapi.hubeidaily.net/amc/client/searchContentToken"

    params = {
        "word": "东湖快语",
        "token": "0b666e2af67e1529252c3cc94133c837",  # URL 参数中的 token
        "requestTime": "1765520374885",               # 2025-12-12 15:19:34.885
        "fromFlag": "0",
        "nodeCode": "ecdc5307-888e-4322-8817-f04bd81a7e82",
        "pageNo": "0",
        "pageSize": "20"
    }

    headers = {
        "User-Agent": "Dalvik/2.1.0 (Linux; U; Android 13; M2012K11AC Build/TKQ1.221114.001)",
        "Connection": "Keep-Alive",
        "Accept-Encoding": "gzip",
        "requestTime": "1765520374885",  # 与 URL 中一致
        "deviceId": "aa184de84d720e31edd96e3d31aec816",
        "token": "4086ab0b2c1d717b40df0e8efa981dea",  # Header 中的 token
        "reqdeviceid": "a7842e75e2e041d3a8db8aabd1070f3f",
        "reqsign": "AqqWqYjcKb/kNabkL/zNqhp05r+Hvosslzl9ypB48yfEZYIA9NktW0MDGeV+QhlaYXi9FsRpXuP5pnlSyN4aTcW4c5PorgvSF9oePZ48cTutaeuhYrDBYiIGnFYQ2u0LFr0GMeFI+z6nrfiqTjg7V3pMzC/R3xfURoFCqF8ttKkJtemodpHg3YI5bJm0szR4Q2gYXuh27D0kpl8QZGRBK3lvsG8nWZGBQbZzpydaGQS/m/JNgdkOWfYAuTMS3KWsVFs+PTpILMhi2Z12g7NTRGMRCpxtlV0/zk26zLtIshY3GQM03mvJHCNLbQwxSq9b0koR/JOVdfN36huvhKQi4w==",
        "Cookie": '$Version="1"; acw_tc="1a193f8a17655203248665009e2140dbf16fe1eb1f4e43f30e5fe3c187b67a";$Path="/";$Domain="hbrbapi.hubeidaily.net"'
    }

    try:
        resp = requests.get(url, headers=headers, params=params, timeout=10)
        resp.raise_for_status()
        data = resp.json()

        # 检查是否成功
        if data.get("suc") != 1:
            message = data.get("message", "Unknown error")
            print(f"[ERROR] API 返回失败: {message}")
            return None

        news_list = data.get("data", {}).get("list", [])
        if not news_list:
            return None

        latest = news_list[0]

        title = latest.get("title", "")
        url = (
            latest.get("url", "")
            or latest.get("shareUrl", "")
            or latest.get("link", "")
        )

        # 尝试提取发布时间（支持字符串、秒、毫秒）
        pub_time_raw = (
            latest.get("publishTime")
            or latest.get("createTime")
            or latest.get("time")
        )

        publish_time_str = None
        if pub_time_raw:
            try:
                # 如果是数字（时间戳）
                if isinstance(pub_time_raw, (int, float)) or (isinstance(pub_time_raw, str) and pub_time_raw.isdigit()):
                    ts = int(pub_time_raw)
                    if ts > 1e12:  # 毫秒
                        ts //= 1000
                    publish_time_str = datetime.fromtimestamp(ts).strftime("%Y-%m-%d %H:%M:%S")
                else:
                    # 可能是字符串如 "2025-12-12 15:00:00"
                    publish_time_str = str(pub_time_raw).strip()
            except Exception:
                pass

        return title, publish_time_str, url, None

    except Exception as e:
        print(f"[ERROR] 获取湖北日报「东湖快语」失败: {e}")
        return None


if __name__ == "__main__":
    result = get_latest_hbrb_donghu_kuaiyu()
    if result:
        title, pub_time, url, _ = result
        print(f"标题: {title}")
        if pub_time:
            print(f"发布时间: {pub_time}")
        print(f"链接: {url}")
    else:
        print("未获取到湖北日报「东湖快语」文章（可能 token/reqsign 已过期）")