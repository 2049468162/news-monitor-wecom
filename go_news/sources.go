package main

import "time"

// NewsSource 新闻源配置
type NewsSource struct {
	Name string
	Func func() (*NewsResult, time.Duration)
}

// 定义新闻源列表（包含所有新闻接口）
var newsSources = []NewsSource{
	// 北京日报
	{"北京日报-锐评", GetLatestBJDRuiping},
	
	// 羊城晚报
	{"羊城晚报", GetLatestYCWB},
	
	// 澎湃新闻
	{"澎湃新闻-时论", GetLatestPengpaiShelun},
	{"澎湃新闻-中国政库", GetLatestPengpaiZgzk},
	{"澎湃新闻-澎湃评论", GetLatestPengpaiPppl},
	{"澎湃新闻-政知", GetLatestPengpaiZcjzs},
	{"澎湃新闻-经济观察", GetLatestPengpaiJjj},
	
	// 新京报
	{"新京报-快评", GetLatestBJNewsColumn502},
	{"新京报-社论", GetLatestBJNewsColumn501},
	{"新京报-专栏", GetLatestBJNewsColumn503},
	{"新京报-北京新闻", GetLatestXJBLatest},
	{"新京报-社论2", GetLatestXJBSL},
	
	// 极目新闻
	{"极目新闻", GetLatestCTDSB},
	
	// 红网新闻
	{"红网新闻", GetLatestHongwang},
	
	// 上观新闻
	{"上观新闻", GetLatestShobserver},
	{"上观新闻-子栏目7", GetLatestShobserverSubsection7},
	{"上观新闻-子栏目319", GetLatestShobserverSubsection319},
	
	// 第一财经
	{"第一财经-壹快评", GetLatestDYCJ},
	{"第一财经-时评", GetLatestDYCJSY},
	
	// 财新新闻
	{"财新-观点", GetLatestCaixinGd},
	{"财新-专栏", GetLatestCaixinZj},
	{"财新-金融", GetLatestCaixinJr},
	{"财新-民生", GetLatestCaixinMs},
	{"财新-数据", GetLatestCaixinSj},
	{"财新-健康", GetLatestCaixinJk},
	{"财新-宏观", GetLatestCaixinHk},
	{"财新-科技", GetLatestCaixinKj},
	{"财新-商业", GetLatestCaixinSy},
	
	// 联合早报
	{"联合早报-NSDD", GetLatestZaobaoNSDD},
	{"联合早报-JS", GetLatestZaobaoJS},
	
	// 半岛新闻
	{"半岛新闻-记者1", GetLatestBDAppReporter},
	{"半岛新闻-记者2", GetLatestBDAppReporter1},
	{"半岛新闻-时评", GetLatestBDAppShiping},
	
	// 上游新闻（重庆晨报）
	{"重庆晨报-栏目7749", GetLatestShangyouCQCB},
	{"重庆晨报-栏目7752", GetLatestShangyouCQCB1},
	
	// 每日经济新闻
	{"每日经济新闻-每经热评", GetLatestMRJJReping},
	
	// 湖北日报
	{"湖北日报-东湖快语", GetLatestHBRBDonghuKuaiyu},
	
	// 安徽新闻
	{"安徽新闻-4307", GetLatestAHApp4307},
	{"安徽新闻-4307-2", GetLatestAHApp43071},
	
	// 大皖新闻
	{"大皖新闻-时评", GetLatestDXXWFP},
	{"大皖新闻-专题", GetLatestDXXWZT},
	
	// 大河报
	{"大河报-468", GetLatestDZPlus},
	{"大河报-470", GetLatestDZPlus1},
	
	// 南方都市报
	{"南方都市报", GetLatestDSWBApp},
	
	// 南方周末
	{"南方周末-方舟评论", GetLatestInfzmFangzhou},
	{"南方周末-其他1", GetLatestInfzmFangzhou1},
	{"南方周末-其他2", GetLatestInfzmFangzhou2},
	{"南方周末-其他3", GetLatestInfzmFangzhou3},
	{"南方周末-其他4", GetLatestInfzmFangzhou4},
	
	// 新华社青年
	{"新华社青年-1", GetLatestXHSYouth},
	{"新华社青年-2", GetLatestXHSYouth1},
	{"新华社青年-3", GetLatestXHSYouth2},
	{"新华社青年-4", GetLatestXHSYouth3},
	{"新华社青年-5", GetLatestXHSYouth4},
	
	// 界面新闻
	{"界面新闻-镜面", GetLatestJiemianMirror},
	
	// 封面新闻
	{"封面新闻", GetLatestFM},
	
	// 河北新闻
	{"河北新闻-海报时评", GetLatestHBAppSP},
	
	// 中青在线
	{"中青在线-纵览快评", GetLatestZLXWAppTongju},
	
	// 大湘新闻
	{"大湘新闻", GetLatestDXApp},
	
	// 萧山+
	{"萧山+", GetLatestXDPlus},
	
	// 川观新闻
	{"川观新闻", GetLatestCGApp},
}



