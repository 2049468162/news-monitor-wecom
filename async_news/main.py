"""
异步新闻监控主程序
支持并发请求和耗时统计
"""
import asyncio
import time
from typing import List, Dict, Optional, Tuple

from async_news import (
    bjd_async,
    ycwb_async,
    bjnews_async,
    jmapp_async,
    hongwang_async,
)

# 定义新闻源列表
NEWS_SOURCES = [
    {"name": "北京日报", "func": bjd_async.get_latest_bjd_ruiping},
    {"name": "羊城晚报", "func": ycwb_async.get_latest_ycwb},
    {"name": "新京报", "func": bjnews_async.get_latest_column_502},
    {"name": "极目新闻", "func": jmapp_async.get_latest_ctdsb},
    {"name": "红网新闻", "func": hongwang_async.get_latest_hongwang},
]


async def check_source_async(source: Dict) -> Tuple[str, float, Optional[Tuple], Optional[str]]:
    """
    异步检查单个新闻源
    返回: (源名称, 耗时(秒), 结果, 错误信息)
    """
    source_name = source["name"]
    get_func = source["func"]
    
    start_time = time.time()
    error_msg = None
    try:
        result = await get_func()
        elapsed = time.time() - start_time
        
        if result and len(result) >= 3:
            title, _, url = result[0], result[1], result[2]
            if title and url:
                return source_name, elapsed, result, None
            else:
                error_msg = "标题或链接为空"
                return source_name, elapsed, None, error_msg
        else:
            error_msg = "函数返回None或数据格式不正确"
            return source_name, elapsed, None, error_msg
    except Exception as e:
        elapsed = time.time() - start_time
        error_msg = str(e)
        return source_name, elapsed, None, error_msg


async def main():
    """主函数 - 并发检查所有新闻源"""
    print("=" * 60)
    print("异步新闻监控系统启动")
    print("=" * 60)
    print(f"监控 {len(NEWS_SOURCES)} 个新闻源:")
    for source in NEWS_SOURCES:
        print(f"  - {source['name']}")
    print("=" * 60)
    print()
    
    # 记录总开始时间
    total_start = time.time()
    
    # 并发执行所有检查
    tasks = [check_source_async(source) for source in NEWS_SOURCES]
    results = await asyncio.gather(*tasks)
    
    # 计算总耗时
    total_elapsed = time.time() - total_start
    
    # 打印结果
    print("\n" + "=" * 60)
    print("检查结果:")
    print("=" * 60)
    
    success_count = 0
    for source_name, elapsed, result, error_msg in results:
        if result and len(result) >= 3:
            title, _, url = result[0], result[1], result[2]
            print(f"✅ [{source_name}] 成功")
            print(f"   标题: {title[:50] if title else 'N/A'}...")
            print(f"   链接: {url if url else 'N/A'}")
            print(f"   耗时: {elapsed:.3f}秒")
            success_count += 1
        else:
            print(f"❌ [{source_name}] 失败")
            print(f"   耗时: {elapsed:.3f}秒")
            if error_msg:
                print(f"   原因: {error_msg}")
            else:
                print(f"   原因: 函数返回None（可能是API返回空数据或网络问题）")
        print()
    
    print("=" * 60)
    print(f"总计: {success_count}/{len(NEWS_SOURCES)} 成功")
    print(f"总耗时: {total_elapsed:.3f}秒")
    print(f"平均耗时: {total_elapsed/len(NEWS_SOURCES):.3f}秒/源")
    print("=" * 60)
    
    # 性能对比（假设同步版本）
    print("\n性能对比:")
    print(f"  异步版本总耗时: {total_elapsed:.3f}秒")
    print(f"  同步版本预估耗时: {sum(elapsed for _, elapsed, _, _ in results):.3f}秒")
    print(f"  性能提升: {sum(elapsed for _, elapsed, _, _ in results) / total_elapsed:.2f}x")


if __name__ == "__main__":
    asyncio.run(main())

