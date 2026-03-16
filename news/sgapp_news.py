import requests

def get_shobserver_section(section_id=44, page_num=1, page_size=10):
    url = "https://services.shobserver.cn/news/sectionNews"
    
    data = {
        "uid": "0",
        "times": "1765179961090",      # 时间戳（毫秒）
        "sign": "2aa99e7562cd7554b79a835394e5db0f",  # 签名
        "pageSize": str(page_size),
        "sectionId": str(section_id),
        "pageNum": str(page_num),
        "versionCode": "11.1.0",
        "platform": "2",               # 2 可能代表 Android
    }

    headers = {
        "User-Agent": "okhttp/4.10.0",
        "Connection": "Keep-Alive",
        "Accept-Encoding": "gzip",
        "Content-Type": "application/x-www-form-urlencoded",
    }

    resp = requests.post(url, headers=headers, data=data, timeout=10)
    resp.raise_for_status()
    data = resp.json()
    item = data["object"]["originalNewsList"][0]          # 最新一条
    title = item["title"]
    url = f"https://www.shobserver.com/staticsg/res/html/web/newsDetail.html?id={item['id']}"
    return title,None ,url,None
def get_shobserver_subsection_news(
    subsection_id=7,
    times=1765180699456,  # 必须与 sign 匹配！建议从抓包复制
    sign="5260d9d6460e4faa30847388f4957a7a",  # 必须有效
    pagesize=10,
    page=1,
    uid=0,
    lastpublishtime=0,
    lastnewsid=0,
    versionCode="11.1.0",
    platform=2
):
    """
    爬取上观新闻指定子栏目的新闻列表（如 subsectionid=7）
    返回第一条新闻的 (title, url)
    """
    url = "https://services.shobserver.cn/news/get/subsectionidWithNidPtime"
    
    data = {
        "uid": str(uid),
        "times": str(times),
        "lastpublishtime": str(lastpublishtime),
        "pagesize": str(pagesize),
        "sign": sign,
        "subsectionid": str(subsection_id),
        "page": str(page),
        "lastnewsid": str(lastnewsid),
        "versionCode": versionCode,
        "platform": str(platform),
    }
    headers = {
        "User-Agent": "okhttp/4.10.0",
        "Connection": "Keep-Alive",
        "Accept-Encoding": "gzip",
        "Content-Type": "application/x-www-form-urlencoded",
    }

    resp = requests.post(url, headers=headers, data=data, timeout=10)
    resp.raise_for_status()
    data = resp.json()
    item = data["object"]["newsList"][0]          # 最新一条
    title = item["title"]
    url = f"https://www.shobserver.com/staticsg/res/html/web/newsDetail.html?id={item['id']}"
    return title,None ,url,None

def fetch_shobserver_news_by_subsection(subsection_id=378):
    """
    爬取上观新闻指定 subsectionid 的最新新闻（使用你提供的 curl 参数）
    返回 (title, url)
    """
    url = "https://services.shobserver.cn/news/get/subsectionidWithNidPtime"

    # 使用你 curl 中的参数（请确保 sign 和 times 是最新有效的！）
    data = {
        "uid": "0",
        "times": "1765181060608",          # ← 来自你的 curl
        "lastpublishtime": "0",
        "pagesize": "10",
        "sign": "e5be0fd64079fbd86f1c74cb18ed13e4",  # ← 关键！必须有效
        "subsectionid": str(subsection_id),
        "page": "1",
        "lastnewsid": "0",
        "versionCode": "11.1.0",
        "platform": "2"
    }


    headers = {
        "User-Agent": "okhttp/4.10.0",
        "Connection": "Keep-Alive",
        "Accept-Encoding": "gzip",
        "Content-Type": "application/x-www-form-urlencoded",
    }

    resp = requests.post(url, headers=headers, data=data, timeout=10)
    resp.raise_for_status()
    data = resp.json()
    item = data["object"]["newsList"][0]          # 最新一条
    title = item["title"]
    url = f"https://www.shobserver.com/staticsg/res/html/web/newsDetail.html?id={item['id']}"
    return title,None ,url,None


def get_news_from_subsection_319():
    """
    使用你提供的 curl 参数，爬取上观新闻 subsectionid=319 的最新新闻
    返回 (title, url)
    """
    url = "https://services.shobserver.cn/news/get/subsectionidWithNidPtime"

    # 使用你 curl 中的精确参数（请确保在有效期内！）
    data = {
        "uid": "0",
        "times": "1765181357928",          # ← 来自你的 curl
        "lastpublishtime": "0",
        "pagesize": "10",
        "sign": "d5c38e42cf4d76e32dad1a14bf61374d",  # ← 关键签名
        "subsectionid": "319",
        "page": "1",
        "lastnewsid": "0",
        "versionCode": "11.1.0",
        "platform": "2"
    }


    headers = {
        "User-Agent": "okhttp/4.10.0",
        "Connection": "Keep-Alive",
        "Accept-Encoding": "gzip",
        "Content-Type": "application/x-www-form-urlencoded",
    }

    resp = requests.post(url, headers=headers, data=data, timeout=10)
    resp.raise_for_status()
    data = resp.json()
    item = data["object"]["newsList"][0]          # 最新一条
    title = item["title"]
    url = f"https://www.shobserver.com/staticsg/res/html/web/newsDetail.html?id={item['id']}"
    return title,None ,url,None

def fetch_shobserver_subsection_516():
    """
    爬取上观新闻 subsectionid=516 的最新一条新闻
    使用你提供的 curl 参数
    返回 (title, url)
    """
    url = "https://services.shobserver.cn/news/get/subsectionidWithNidPtime"

    data = {
        "uid": "0",
        "times": "1765181497026",          # ← 来自你的 curl
        "lastpublishtime": "0",
        "pagesize": "10",
        "sign": "adcefa246235a549f051cebf422bf693",  # ← 关键签名
        "subsectionid": "516",
        "page": "1",
        "lastnewsid": "0",
        "versionCode": "11.1.0",
        "platform": "2"
    }


    headers = {
        "User-Agent": "okhttp/4.10.0",
        "Connection": "Keep-Alive",
        "Accept-Encoding": "gzip",
        "Content-Type": "application/x-www-form-urlencoded",
    }

    resp = requests.post(url, headers=headers, data=data, timeout=10)
    resp.raise_for_status()
    data = resp.json()
    item = data["object"]["newsList"][0]          # 最新一条
    title = item["title"]
    url = f"https://www.shobserver.com/staticsg/res/html/web/newsDetail.html?id={item['id']}"
    return title,None ,url,None
# 示例：获取上观新闻 sectionId=44 的第一页
if __name__ == "__main__":
    # title,_, url, _ = get_shobserver_section()
    # print(f"标题: {title}")
    # print(f"链接: {url}")
    # title,_, url, _ = get_shobserver_subsection_news()
    # print(f"标题: {title}")
    # print(f"链接: {url}")
    title,_, url, _ = fetch_shobserver_subsection_516()
    print(f"标题: {title}")
    print(f"链接: {url}")