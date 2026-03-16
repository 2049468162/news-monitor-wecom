import ssl
import requests
from bs4 import BeautifulSoup
from datetime import datetime
import pytz
import urllib3
urllib3.disable_warnings(urllib3.exceptions.InsecureRequestWarning)

from requests.adapters import HTTPAdapter
from urllib3.poolmanager import PoolManager

# ---------- 1. 兼容 urllib3 2.x 的“旧协议”适配器 ----------
class LegacyTLSAdapter(HTTPAdapter):
    def init_poolmanager(self, connections, maxsize, block=False, **pool_kwargs):
        ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
        ctx.set_ciphers('DEFAULT@SECLEVEL=1')
        ctx.minimum_version = ssl.TLSVersion.MINIMUM_SUPPORTED

        # 关键：关闭校验，和 requests 的 verify=False 保持一致
        ctx.check_hostname = False
        ctx.verify_mode = ssl.CERT_NONE

        pool_kwargs['ssl_context'] = ctx
        self.poolmanager = PoolManager(
            num_pools=connections,
            maxsize=maxsize,
            block=block,
            **pool_kwargs
        )

# ---------- 2. 业务函数完全不变 ----------
HEADERS = {
    "User-Agent": ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) "
                   "AppleWebKit/537.36 (KHTML, like Gecko) "
                   "Chrome/126.0.0.0 Safari/537.36")
}

def get_latest_jx_bwzg():
    list_url = "https://jxcomment.jxnews.com.cn/original/bwzg/"
    s = requests.Session()
    s.mount("https://", LegacyTLSAdapter())   # 前面已给出，别忘了贴进来
    try:
        resp = s.get(list_url, headers=HEADERS, timeout=10, verify=False)
        resp.raise_for_status()
        resp.encoding = resp.apparent_encoding
        soup = BeautifulSoup(resp.text, "lxml")

        # 第一条
        first_dl = soup.select_one("div.newslist dl")
        if not first_dl:
            return None

        a_tag = first_dl.select_one("dt a")
        title = a_tag.get_text(strip=True)
        url = a_tag["href"].strip()

        return title, None, url, None
    except Exception as e:
        print(f"[Error] 抓取江西新闻大江时评失败: {e}")
        return None

def get_latest_jx_djgd():
    list_url = "https://jxcomment.jxnews.com.cn/djgd/"
    s = requests.Session()
    s.mount("https://", LegacyTLSAdapter())   # 前面已给出，别忘了贴进来
    try:
        resp = s.get(list_url, headers=HEADERS, timeout=10, verify=False)
        resp.raise_for_status()
        resp.encoding = resp.apparent_encoding
        soup = BeautifulSoup(resp.text, "lxml")

        # 第一条
        first_dl = soup.select_one("div.newslist dl")
        if not first_dl:
            return None

        a_tag = first_dl.select_one("dt a")
        title = a_tag.get_text(strip=True)
        url = a_tag["href"].strip()

        return title, None, url, None
    except Exception as e:
        print(f"[Error] 抓取江西新闻大江时评失败: {e}")
        return None

if __name__ == "__main__":
    ret = get_latest_jx_bwzg()
    if ret:
        print("标题:", ret[0], "\n链接:", ret[2])
    else:
        print("未获取到文章")
    ret = get_latest_jx_djgd()
    if ret:
        print("标题:", ret[0], "\n链接:", ret[2])
    else:
        print("未获取到文章")