import requests
import hashlib
import time
import threading
import json
import os
from concurrent.futures import ThreadPoolExecutor
from news import bdapp,shangyou_news,hongwang_news,dxapp_news,ahapp_news,jmapp_news,bjnews_news,pengpai_news,dycj_news,ycwb_news,bjd_xinwen,zaobao_nsdd


# 配置参数
QYWECHAT_WEBHOOK = "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=YOUR_KEY"
STATE_FILE = "news_state.json"  # 状态存储文件
CHECK_INTERVAL = 0
MAX_WORKERS = 20
REQUEST_TIMEOUT = 10

# 定义监控源列表
NEWS_SOURCES = [
    {"name": "APP北京日报", "func": bjd_xinwen.get_latest_bjd_ruiping},
    {"name": "APP羊城晚报", "func": ycwb_news.get_latest_ycwb},
    {"name": "APP澎湃新闻", "func": pengpai_news.get_thepaper_shelun},
    {"name": "APP澎湃新闻1", "func": pengpai_news.get_thepaper_zgzk},
    {"name": "APP澎湃新闻4", "func": pengpai_news.get_thepaper_pppl},
    {"name": "APP新京报", "func": bjnews_news.get_latest_column_502},
    {"name": "APP新京报-社论", "func": bjnews_news.get_latest_column_501},
    {"name": "APP新京报-专栏", "func": bjnews_news.get_latest_column_503},

]
# 状态管理类
class NewsStateManager:
    def __init__(self):
        self.state = {source["name"]: {"hashes": [], "timestamp": 0} for source in NEWS_SOURCES}
        self.lock = threading.Lock()
    
    def update_state(self, source_name, content_hash):
        """新增哈希，保持最多5条（最新在前）"""
        with self.lock:
            entry = self.state.setdefault(source_name, {"hashes": [], "timestamp": 0})
            hashes = entry["hashes"]
            if content_hash not in hashes:
                hashes.insert(0, content_hash)
                if len(hashes) > 5:
                    hashes.pop()  # 保持最多5个
                entry["timestamp"] = time.time()
    
    def is_duplicate(self, source_name, content_hash):
        """判断是否为重复文章"""
        entry = self.state.get(source_name)
        if not entry:
            return False
        return content_hash in entry.get("hashes", [])


# 初始化状态管理器（纯内存）
state_manager = NewsStateManager()


def push_wechat(title, url, source):
    """推送到企业微信（保持不变）"""
    markdown_content = f"{source}:{title}\n{url}"
    payload = {
        "msgtype": "markdown",
        "markdown": {"content": markdown_content}
    }
    try:
        response = requests.post(QYWECHAT_WEBHOOK, json=payload, timeout=REQUEST_TIMEOUT)
        return response.json().get('errcode', -1) == 0
    except Exception as e:
        print(f"推送失败: {str(e)}")
        return False


def get_content_hash(title, url):
    """使用标题+URL生成唯一标识（保持不变）"""
    unique_str = f"{title}|{url}"
    return hashlib.md5(unique_str.encode()).hexdigest()


def check_source(source):
    source_name = source["name"]
    get_func = source["func"]
    
    try:
        result = get_func()
        if not result or len(result) < 4:
            return f"[{source_name}] 获取文章失败"
        
        title, _, url, publish_time = result
        if not title or not url:
            return f"[{source_name}] 标题或链接为空，已跳过"
        
        current_hash = get_content_hash(title, url)

        if state_manager.is_duplicate(source_name, current_hash):
            return f"[{source_name}] 无新文章（已推送过）"
        
        # 先记录哈希（防止重复），再尝试推送
        state_manager.update_state(source_name, current_hash)

        if push_wechat(title, url, source_name):
            return f"[{source_name}] 推送成功: {title[:20]}..."
        else:
            return f"[{source_name}] 推送失败，但已记录哈希防止重复推送"
    except Exception as e:
        return f"[{source_name}] 错误: {str(e)}"


def main_loop():
    """主监控循环（保持不变）"""
    print("新闻监控已启动，监控以下来源：")
    for source in NEWS_SOURCES:
        print(f"- {source['name']}")
    
    with ThreadPoolExecutor(max_workers=MAX_WORKERS) as executor:
        while True:
            start_time = time.time()
            results = list(executor.map(check_source, NEWS_SOURCES))
            
            log_output = "\n".join(results)
            print(f"{time.strftime('%Y-%m-%d %H:%M:%S')} 检查结果:\n{log_output}\n")
            
            elapsed = time.time() - start_time
            sleep_time = max(0, CHECK_INTERVAL - elapsed)
            if sleep_time > 0:
                time.sleep(sleep_time)


if __name__ == "__main__":
    main_loop()