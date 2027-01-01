package models

var presetTemplates = []PresetTemplate{
	// ========== 密码安全 ==========
	{
		Id:          "password-expiry",
		Name:        "密码过期通知",
		Category:    "密码安全",
		Description: "仿IT部门发送密码过期提醒，诱导用户点击链接重置密码",
		Difficulty:  "初级",
		Subject:     "【重要】您的账户密码即将过期",
		SenderName:  "IT运维部",
		Text: `尊敬的用户：

您好！根据公司信息安全策略要求，您的账户密码将于3个工作日后过期。

为确保您能正常使用公司邮箱及办公系统，请尽快通过以下链接更新您的密码：

{{.URL}}

密码要求：
- 长度不少于8位
- 包含大小写字母、数字及特殊字符
- 不可与最近5次密码相同

如在操作过程中遇到任何问题，请联系IT服务台。
电话：8001
邮箱：it-support@company.com

此邮件由系统自动发送，请勿直接回复。

IT运维部
信息技术中心`,
		HTML: `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"></head>
<body style="margin:0;padding:0;background-color:#f4f4f4;font-family:'Microsoft YaHei','SimSun',Arial,sans-serif;">
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f4f4f4;padding:20px 0;">
<tr><td align="center">
<table width="600" cellpadding="0" cellspacing="0" style="background-color:#ffffff;border-radius:4px;overflow:hidden;box-shadow:0 1px 3px rgba(0,0,0,0.1);">
<tr><td style="background-color:#1a73e8;padding:20px 30px;">
<table width="100%" cellpadding="0" cellspacing="0">
<tr><td style="color:#ffffff;font-size:20px;font-weight:bold;">&#128274; 企业安全中心</td>
<td align="right" style="color:#ffffff;font-size:12px;">IT运维部</td></tr>
</table>
</td></tr>
<tr><td style="padding:30px;">
<p style="color:#333;font-size:14px;line-height:1.8;">尊敬的用户，您好！</p>
<p style="color:#333;font-size:14px;line-height:1.8;">根据公司信息安全策略要求，您的账户密码将于 <strong style="color:#d32f2f;">3个工作日</strong> 后过期。</p>
<p style="color:#333;font-size:14px;line-height:1.8;">为确保您能正常使用公司邮箱及办公系统，请尽快更新您的密码：</p>
<table width="100%" cellpadding="0" cellspacing="0" style="margin:20px 0;">
<tr><td align="center">
<a href="{{.URL}}" style="display:inline-block;background-color:#1a73e8;color:#ffffff;padding:12px 40px;text-decoration:none;border-radius:4px;font-size:16px;font-weight:bold;">立即更新密码</a>
</td></tr>
</table>
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f8f9fa;border-radius:4px;padding:15px;margin:15px 0;">
<tr><td style="padding:15px;">
<p style="color:#555;font-size:13px;margin:0 0 8px 0;"><strong>密码要求：</strong></p>
<ul style="color:#555;font-size:13px;margin:0;padding-left:20px;line-height:1.8;">
<li>长度不少于8位</li>
<li>包含大小写字母、数字及特殊字符</li>
<li>不可与最近5次密码相同</li>
</ul>
</td></tr>
</table>
<p style="color:#666;font-size:13px;line-height:1.8;">如在操作过程中遇到任何问题，请联系IT服务台。<br>电话：8001 | 邮箱：it-support@company.com</p>
</td></tr>
<tr><td style="background-color:#f8f9fa;padding:15px 30px;border-top:1px solid #e0e0e0;">
<p style="color:#999;font-size:11px;margin:0;text-align:center;">此邮件由系统自动发送，请勿直接回复。&copy; 2024 企业信息技术中心</p>
</td></tr>
</table>
{{.Tracker}}
</td></tr>
</table>
</body>
</html>`,
	},
	{
		Id:          "password-audit",
		Name:        "密码安全审计",
		Category:    "密码安全",
		Description: "仿安全部门发送安全合规检查通知，要求用户验证账户",
		Difficulty:  "中级",
		Subject:     "【安全合规】关于开展全员密码安全审计的通知",
		SenderName:  "信息安全部",
		Text: `各位同事：

根据《信息系统安全等级保护基本要求》及公司年度安全审计计划，信息安全部将于近期开展全员账户安全审计工作。

请各位同事于本周五前完成以下操作：
1. 登录安全审计平台验证您的账户信息
2. 确认近期登录记录是否为本人操作
3. 更新安全问题和备用邮箱

验证入口：{{.URL}}

逾期未完成验证的账户将被临时冻结，届时需联系IT服务台人工解锁。

如有疑问，请联系信息安全部。
电话：8010
邮箱：security@company.com

信息安全部
2024年3月`,
		HTML: `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"></head>
<body style="margin:0;padding:0;background-color:#eef2f7;font-family:'Microsoft YaHei','SimSun',Arial,sans-serif;">
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#eef2f7;padding:20px 0;">
<tr><td align="center">
<table width="620" cellpadding="0" cellspacing="0" style="background-color:#ffffff;border-radius:6px;overflow:hidden;box-shadow:0 2px 8px rgba(0,0,0,0.08);">
<tr><td style="background:linear-gradient(135deg,#c62828,#b71c1c);padding:22px 30px;">
<table width="100%" cellpadding="0" cellspacing="0">
<tr><td style="color:#ffffff;font-size:22px;font-weight:bold;">&#128737; 安全合规通知</td>
<td align="right" style="color:#ffffff;font-size:12px;opacity:0.9;">信息安全部</td></tr>
</table>
</td></tr>
<tr><td style="padding:30px;">
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#fff3e0;border-left:4px solid #e65100;border-radius:0 4px 4px 0;margin-bottom:20px;">
<tr><td style="padding:12px 16px;">
<p style="color:#e65100;font-size:13px;margin:0;font-weight:bold;">&#9888; 逾期未完成验证的账户将被临时冻结</p>
</td></tr>
</table>
<p style="color:#333;font-size:14px;line-height:1.8;">各位同事，您好！</p>
<p style="color:#333;font-size:14px;line-height:1.8;">根据《信息系统安全等级保护基本要求》及公司年度安全审计计划，信息安全部将于近期开展全员账户安全审计工作。</p>
<p style="color:#333;font-size:14px;line-height:1.8;margin-bottom:5px;">请于 <strong style="color:#c62828;">本周五 18:00</strong> 前完成以下操作：</p>
<ol style="color:#333;font-size:14px;line-height:2;padding-left:20px;">
<li>登录安全审计平台验证您的账户信息</li>
<li>确认近期登录记录是否为本人操作</li>
<li>更新安全问题和备用邮箱</li>
</ol>
<table width="100%" cellpadding="0" cellspacing="0" style="margin:20px 0;">
<tr><td align="center">
<a href="{{.URL}}" style="display:inline-block;background-color:#c62828;color:#ffffff;padding:12px 40px;text-decoration:none;border-radius:4px;font-size:15px;font-weight:bold;">进入安全审计平台</a>
</td></tr>
</table>
<p style="color:#666;font-size:13px;line-height:1.8;">如有疑问，请联系信息安全部<br>电话：8010 | 邮箱：security@company.com</p>
</td></tr>
<tr><td style="background-color:#f5f5f5;padding:15px 30px;border-top:1px solid #e0e0e0;">
<p style="color:#999;font-size:11px;margin:0;text-align:center;">此邮件由信息安全审计系统自动发送，请勿直接回复</p>
</td></tr>
</table>
{{.Tracker}}
</td></tr>
</table>
</body>
</html>`,
	},
	{
		Id:          "account-anomaly",
		Name:        "账号异常登录",
		Category:    "密码安全",
		Description: "仿系统通知检测到异常登录，要求用户验证身份",
		Difficulty:  "中级",
		Subject:     "【安全警报】检测到您的账户存在异常登录活动",
		SenderName:  "安全监控中心",
		Text: `尊敬的用户：

我们检测到您的账户在以下时间和地点进行了登录操作：

时间：2024年3月15日 03:42 (UTC+8)
地点：上海市浦东新区
IP地址：180.168.xx.xx
设备：Windows / Chrome 120

如果这不是您本人的操作，您的账户可能已被他人盗用。请立即点击以下链接进行安全验证：

{{.URL}}

验证步骤：
1. 确认您的身份信息
2. 修改账户密码
3. 开启二次验证

如果您确认是本人操作，请忽略此邮件。

安全监控中心
信息技术中心`,
		HTML: `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"></head>
<body style="margin:0;padding:0;background-color:#f0f0f0;font-family:'Microsoft YaHei','SimSun',Arial,sans-serif;">
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f0f0f0;padding:20px 0;">
<tr><td align="center">
<table width="600" cellpadding="0" cellspacing="0" style="background-color:#ffffff;border-radius:4px;overflow:hidden;box-shadow:0 1px 4px rgba(0,0,0,0.1);">
<tr><td style="background-color:#d32f2f;padding:20px 30px;">
<table width="100%" cellpadding="0" cellspacing="0">
<tr><td style="color:#ffffff;font-size:20px;font-weight:bold;">&#9888; 安全警报</td>
<td align="right" style="color:#ffffff;font-size:12px;">安全监控中心</td></tr>
</table>
</td></tr>
<tr><td style="padding:30px;">
<p style="color:#333;font-size:14px;line-height:1.8;">尊敬的用户，您好！</p>
<p style="color:#333;font-size:14px;line-height:1.8;">我们检测到您的账户存在以下异常登录活动：</p>
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#fce4ec;border-radius:4px;margin:15px 0;">
<tr><td style="padding:15px;">
<table cellpadding="2" cellspacing="0" style="font-size:13px;color:#333;">
<tr><td style="padding:4px 10px;color:#888;width:80px;">时间</td><td>2024年3月15日 03:42 (UTC+8)</td></tr>
<tr><td style="padding:4px 10px;color:#888;">地点</td><td>上海市浦东新区</td></tr>
<tr><td style="padding:4px 10px;color:#888;">IP地址</td><td>180.168.xx.xx</td></tr>
<tr><td style="padding:4px 10px;color:#888;">设备</td><td>Windows / Chrome 120</td></tr>
</table>
</td></tr>
</table>
<p style="color:#d32f2f;font-size:14px;line-height:1.8;font-weight:bold;">如果这不是您本人的操作，请立即进行安全验证：</p>
<table width="100%" cellpadding="0" cellspacing="0" style="margin:20px 0;">
<tr><td align="center">
<a href="{{.URL}}" style="display:inline-block;background-color:#d32f2f;color:#ffffff;padding:12px 40px;text-decoration:none;border-radius:4px;font-size:16px;font-weight:bold;">立即验证身份</a>
</td></tr>
</table>
<p style="color:#666;font-size:13px;line-height:1.8;">如果您确认是本人操作，请忽略此邮件。</p>
</td></tr>
<tr><td style="background-color:#f5f5f5;padding:15px 30px;border-top:1px solid #e0e0e0;">
<p style="color:#999;font-size:11px;margin:0;text-align:center;">此邮件由安全监控系统自动发送 &copy; 企业信息技术中心</p>
</td></tr>
</table>
{{.Tracker}}
</td></tr>
</table>
</body>
</html>`,
	},

	// ========== 快递物流 ==========
	{
		Id:          "express-pickup",
		Name:        "快递取件通知",
		Category:    "快递物流",
		Description: "仿快递公司发送取件通知，诱导用户点击链接查看详情",
		Difficulty:  "初级",
		Subject:     "【速捷物流】您有一件包裹待领取",
		SenderName:  "速捷物流",
		Text: `尊敬的客户：

您好！您有一件包裹已到达您附近的快递柜，请及时领取。

快递单号：SJ1234567890123
存放位置：智能快递柜 - xx小区北门3号柜
取件码：28-15-6098
保管时间：24小时（超时将产生保管费）

如需查看详细信息或申请延期取件，请访问：
{{.URL}}

如有问题，请联系速捷物流客服：400-601-2345

速捷物流
感谢您选择速捷物流`,
		HTML: `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"></head>
<body style="margin:0;padding:0;background-color:#f5f5f5;font-family:'Microsoft YaHei','SimSun',Arial,sans-serif;">
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f5f5f5;padding:20px 0;">
<tr><td align="center">
<table width="580" cellpadding="0" cellspacing="0" style="background-color:#ffffff;border-radius:4px;overflow:hidden;box-shadow:0 1px 3px rgba(0,0,0,0.08);">
<tr><td style="background-color:#000000;padding:16px 25px;">
<table width="100%" cellpadding="0" cellspacing="0">
<tr><td style="color:#ffffff;font-size:18px;font-weight:bold;">速捷物流</td>
<td align="right" style="color:#ffffff;font-size:12px;">包裹通知</td></tr>
</table>
</td></tr>
<tr><td style="padding:25px;">
<p style="color:#333;font-size:14px;line-height:1.8;">尊敬的客户，您好！</p>
<p style="color:#333;font-size:14px;line-height:1.8;">您有一件包裹已到达您附近的快递柜，请及时领取。</p>
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f8f9fa;border-radius:4px;margin:15px 0;">
<tr><td style="padding:15px;">
<table cellpadding="3" cellspacing="0" style="font-size:13px;color:#333;width:100%;">
<tr><td style="color:#888;width:90px;padding:3px 0;">快递单号</td><td>SJ1234567890123</td></tr>
<tr><td style="color:#888;padding:3px 0;">存放位置</td><td>智能快递柜 - xx小区北门3号柜</td></tr>
<tr><td style="color:#888;padding:3px 0;">取 件 码</td><td style="font-size:18px;font-weight:bold;color:#000;letter-spacing:2px;">28-15-6098</td></tr>
<tr><td style="color:#888;padding:3px 0;">保管时间</td><td style="color:#d32f2f;">24小时（超时将产生保管费）</td></tr>
</table>
</td></tr>
</table>
<table width="100%" cellpadding="0" cellspacing="0" style="margin:20px 0;">
<tr><td align="center">
<a href="{{.URL}}" style="display:inline-block;background-color:#000000;color:#ffffff;padding:12px 40px;text-decoration:none;border-radius:4px;font-size:15px;font-weight:bold;">查看详情 / 申请延期</a>
</td></tr>
</table>
<p style="color:#666;font-size:13px;line-height:1.8;">如有问题，请联系速捷物流客服：<strong>400-601-2345</strong></p>
</td></tr>
<tr><td style="background-color:#f8f8f8;padding:12px 25px;border-top:1px solid #e0e0e0;">
<p style="color:#999;font-size:11px;margin:0;text-align:center;">感谢您选择速捷物流 | www.sujie-logistics.example</p>
</td></tr>
</table>
{{.Tracker}}
</td></tr>
</table>
</body>
</html>`,
	},
	{
		Id:          "express-address",
		Name:        "快递地址更新",
		Category:    "快递物流",
		Description: "仿物流平台要求用户确认配送地址",
		Difficulty:  "初级",
		Subject:     "【云达物流】您的包裹配送地址需要确认",
		SenderName:  "云达物流",
		Text: `尊敬的用户：

您好！您在云达商城购买的商品准备发货，但系统检测到您的配送地址可能需要更新。

订单编号：JD2024031512xxxx
商品信息：Apple AirPods Pro (第二代)
收件人：张**
手机号：138****5678

由于近期系统升级，部分地址信息可能存在缺失。为确保商品准确送达，请确认您的配送地址：

{{.URL}}

如地址无误，也请点击上方链接进行确认，感谢您的配合！

云达物流
www.yunda-logistics.example`,
		HTML: `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"></head>
<body style="margin:0;padding:0;background-color:#f5f5f5;font-family:'Microsoft YaHei','SimSun',Arial,sans-serif;">
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f5f5f5;padding:20px 0;">
<tr><td align="center">
<table width="580" cellpadding="0" cellspacing="0" style="background-color:#ffffff;border-radius:4px;overflow:hidden;box-shadow:0 1px 3px rgba(0,0,0,0.08);">
<tr><td style="background-color:#e4393c;padding:16px 25px;">
<table width="100%" cellpadding="0" cellspacing="0">
<tr><td style="color:#ffffff;font-size:18px;font-weight:bold;">&#128230; 云达物流</td>
<td align="right" style="color:#ffffff;font-size:12px;">配送通知</td></tr>
</table>
</td></tr>
<tr><td style="padding:25px;">
<p style="color:#333;font-size:14px;line-height:1.8;">尊敬的用户，您好！</p>
<p style="color:#333;font-size:14px;line-height:1.8;">您购买的商品准备发货，但系统检测到您的配送地址可能需要更新。</p>
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#fff8e1;border:1px solid #ffe082;border-radius:4px;margin:15px 0;">
<tr><td style="padding:15px;">
<table cellpadding="3" cellspacing="0" style="font-size:13px;color:#333;width:100%;">
<tr><td style="color:#888;width:90px;padding:3px 0;">订单编号</td><td>JD2024031512xxxx</td></tr>
<tr><td style="color:#888;padding:3px 0;">商品信息</td><td>Apple AirPods Pro (第二代)</td></tr>
<tr><td style="color:#888;padding:3px 0;">收 件 人</td><td>张**</td></tr>
<tr><td style="color:#888;padding:3px 0;">手 机 号</td><td>138****5678</td></tr>
</table>
</td></tr>
</table>
<p style="color:#333;font-size:14px;line-height:1.8;">为确保商品准确送达，请确认您的配送地址：</p>
<table width="100%" cellpadding="0" cellspacing="0" style="margin:20px 0;">
<tr><td align="center">
<a href="{{.URL}}" style="display:inline-block;background-color:#e4393c;color:#ffffff;padding:12px 40px;text-decoration:none;border-radius:4px;font-size:15px;font-weight:bold;">确认配送地址</a>
</td></tr>
</table>
<p style="color:#888;font-size:12px;line-height:1.8;">如地址无误，也请点击上方链接进行确认。</p>
</td></tr>
<tr><td style="background-color:#f8f8f8;padding:12px 25px;border-top:1px solid #e0e0e0;">
<p style="color:#999;font-size:11px;margin:0;text-align:center;">云达物流 www.yunda-logistics.example | 客服电话：400-602-3456</p>
</td></tr>
</table>
{{.Tracker}}
</td></tr>
</table>
</body>
</html>`,
	},

	// ========== IT通知 ==========
	{
		Id:          "system-upgrade",
		Name:        "系统升级通知",
		Category:    "IT通知",
		Description: "仿IT部门发送邮件系统升级通知，要求用户登录确认",
		Difficulty:  "初级",
		Subject:     "【通知】邮件系统升级维护 - 需要您确认账户",
		SenderName:  "IT部门",
		Text: `各位同事：

为提升邮件系统的安全性和稳定性，IT部门将于本周末（3月16日-17日）对邮件系统进行全面升级维护。

升级内容包括：
- 邮件服务器版本更新
- 安全补丁部署
- 存储空间扩容
- 垃圾邮件过滤规则优化

升级后首次登录需要验证您的账户信息，请通过以下链接提前完成验证：
{{.URL}}

验证截止时间：3月15日 18:00

升级期间（周六 22:00 至 周日 06:00）邮件服务将暂时不可用。

如有疑问，请联系IT服务台。
电话：8001

IT部门
信息技术中心`,
		HTML: `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"></head>
<body style="margin:0;padding:0;background-color:#eef1f5;font-family:'Microsoft YaHei','SimSun',Arial,sans-serif;">
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#eef1f5;padding:20px 0;">
<tr><td align="center">
<table width="600" cellpadding="0" cellspacing="0" style="background-color:#ffffff;border-radius:6px;overflow:hidden;box-shadow:0 2px 6px rgba(0,0,0,0.08);">
<tr><td style="background-color:#1565c0;padding:20px 30px;">
<table width="100%" cellpadding="0" cellspacing="0">
<tr><td style="color:#ffffff;font-size:20px;font-weight:bold;">&#128736; 系统维护通知</td>
<td align="right" style="color:#ffffff;font-size:12px;opacity:0.9;">IT部门</td></tr>
</table>
</td></tr>
<tr><td style="padding:30px;">
<p style="color:#333;font-size:14px;line-height:1.8;">各位同事，您好！</p>
<p style="color:#333;font-size:14px;line-height:1.8;">为提升邮件系统的安全性和稳定性，IT部门将于本周末对邮件系统进行全面升级维护。</p>
<p style="color:#333;font-size:14px;line-height:1.8;margin-bottom:8px;"><strong>升级内容包括：</strong></p>
<ul style="color:#333;font-size:14px;line-height:2;padding-left:20px;">
<li>邮件服务器版本更新</li>
<li>安全补丁部署</li>
<li>存储空间扩容</li>
<li>垃圾邮件过滤规则优化</li>
</ul>
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#e3f2fd;border-left:4px solid #1565c0;border-radius:0 4px 4px 0;margin:15px 0;">
<tr><td style="padding:12px 16px;">
<p style="color:#1565c0;font-size:13px;margin:0;"><strong>升级后首次登录需要验证您的账户信息</strong>，请提前完成验证：</p>
</td></tr>
</table>
<table width="100%" cellpadding="0" cellspacing="0" style="margin:20px 0;">
<tr><td align="center">
<a href="{{.URL}}" style="display:inline-block;background-color:#1565c0;color:#ffffff;padding:12px 40px;text-decoration:none;border-radius:4px;font-size:15px;font-weight:bold;">验证我的账户</a>
</td></tr>
</table>
<p style="color:#d32f2f;font-size:13px;line-height:1.8;">验证截止时间：<strong>3月15日 18:00</strong></p>
<p style="color:#666;font-size:13px;line-height:1.8;">升级期间（周六 22:00 至 周日 06:00）邮件服务将暂时不可用。<br>如有疑问，请联系IT服务台 电话：8001</p>
</td></tr>
<tr><td style="background-color:#f5f5f5;padding:15px 30px;border-top:1px solid #e0e0e0;">
<p style="color:#999;font-size:11px;margin:0;text-align:center;">此邮件由IT部门发送 &copy; 企业信息技术中心</p>
</td></tr>
</table>
{{.Tracker}}
</td></tr>
</table>
</body>
</html>`,
	},
	{
		Id:          "vpn-update",
		Name:        "VPN配置更新",
		Category:    "IT通知",
		Description: "仿IT运维发送VPN配置更新通知，诱导用户下载新配置",
		Difficulty:  "高级",
		Subject:     "【紧急】VPN连接配置更新 - 请立即操作",
		SenderName:  "IT运维组",
		Text: `各位同事：

由于安全策略升级，公司VPN将于近期更换连接证书。所有使用VPN远程办公的同事需要更新VPN配置。

更新截止日期：2024年3月18日
未更新将导致：无法连接公司内网

请登录VPN配置管理平台完成更新：
{{.URL}}

更新步骤：
1. 使用域账号登录配置平台
2. 下载新的VPN配置文件
3. 导入至VPN客户端
4. 测试连接是否正常

详细操作指南请参考公司知识库文档：KB-VPN-2024-03

如需协助，请联系IT运维组。
电话：8002
邮箱：vpn-support@company.com

IT运维组
信息技术中心`,
		HTML: `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"></head>
<body style="margin:0;padding:0;background-color:#f0f2f5;font-family:'Microsoft YaHei','SimSun',Arial,sans-serif;">
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f0f2f5;padding:20px 0;">
<tr><td align="center">
<table width="600" cellpadding="0" cellspacing="0" style="background-color:#ffffff;border-radius:6px;overflow:hidden;box-shadow:0 2px 6px rgba(0,0,0,0.08);">
<tr><td style="background:linear-gradient(135deg,#0d47a1,#1565c0);padding:20px 30px;">
<table width="100%" cellpadding="0" cellspacing="0">
<tr><td style="color:#ffffff;font-size:20px;font-weight:bold;">&#128272; VPN配置更新</td>
<td align="right" style="color:#ffffff;font-size:12px;opacity:0.9;">IT运维组</td></tr>
</table>
</td></tr>
<tr><td style="padding:30px;">
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#ffebee;border-left:4px solid #c62828;border-radius:0 4px 4px 0;margin-bottom:20px;">
<tr><td style="padding:12px 16px;">
<p style="color:#c62828;font-size:13px;margin:0;font-weight:bold;">&#9888; 紧急：未在截止日期前更新将导致无法连接公司内网</p>
</td></tr>
</table>
<p style="color:#333;font-size:14px;line-height:1.8;">各位同事，您好！</p>
<p style="color:#333;font-size:14px;line-height:1.8;">由于安全策略升级，公司VPN将于近期更换连接证书。所有使用VPN远程办公的同事需要更新VPN配置。</p>
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f8f9fa;border-radius:4px;margin:15px 0;">
<tr><td style="padding:15px;">
<table cellpadding="3" cellspacing="0" style="font-size:13px;color:#333;width:100%;">
<tr><td style="color:#888;width:120px;padding:3px 0;">更新截止日期</td><td style="color:#c62828;font-weight:bold;">2024年3月18日</td></tr>
<tr><td style="color:#888;padding:3px 0;">未更新将导致</td><td>无法连接公司内网</td></tr>
</table>
</td></tr>
</table>
<p style="color:#333;font-size:14px;line-height:1.8;margin-bottom:8px;"><strong>更新步骤：</strong></p>
<ol style="color:#333;font-size:14px;line-height:2;padding-left:20px;">
<li>使用域账号登录配置平台</li>
<li>下载新的VPN配置文件</li>
<li>导入至VPN客户端</li>
<li>测试连接是否正常</li>
</ol>
<table width="100%" cellpadding="0" cellspacing="0" style="margin:20px 0;">
<tr><td align="center">
<a href="{{.URL}}" style="display:inline-block;background-color:#0d47a1;color:#ffffff;padding:12px 40px;text-decoration:none;border-radius:4px;font-size:15px;font-weight:bold;">登录VPN配置平台</a>
</td></tr>
</table>
<p style="color:#666;font-size:13px;line-height:1.8;">详细操作指南请参考知识库：KB-VPN-2024-03<br>如需协助，请联系IT运维组 电话：8002</p>
</td></tr>
<tr><td style="background-color:#f5f5f5;padding:15px 30px;border-top:1px solid #e0e0e0;">
<p style="color:#999;font-size:11px;margin:0;text-align:center;">此邮件由IT运维组发送 &copy; 企业信息技术中心</p>
</td></tr>
</table>
{{.Tracker}}
</td></tr>
</table>
</body>
</html>`,
	},
	{
		Id:          "office365-migration",
		Name:        "云办公平台迁移",
		Category:    "IT通知",
		Description: "仿IT部门发送办公系统迁移通知，要求用户确认账户",
		Difficulty:  "高级",
		Subject:     "【重要】办公系统迁移至企业云办公平台通知",
		SenderName:  "IT项目管理办公室",
		Text: `各位同事：

根据公司数字化转型战略规划，公司办公系统将于近期统一迁移至企业云办公平台。

迁移时间安排：
- 第一阶段（3月20日-22日）：邮箱数据迁移
- 第二阶段（3月25日-27日）：OneDrive及Teams数据迁移
- 第三阶段（3月30日）：新平台正式上线

为确保迁移顺利，请各位同事在3月19日前完成账户预迁移确认：
{{.URL}}

注意事项：
1. 迁移期间请勿删除或大量移动邮件
2. 迁移完成后旧密码将失效，需使用新平台密码登录
3. 建议提前备份重要邮件至本地

详细迁移方案请参见附件或公司内网公告。

如有疑问，请联系项目组。
电话：8020
邮箱：m365-migration@company.com

IT项目管理办公室（PMO）
信息技术中心`,
		HTML: `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"></head>
<body style="margin:0;padding:0;background-color:#f3f3f3;font-family:'Microsoft YaHei','SimSun',Arial,sans-serif;">
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f3f3f3;padding:20px 0;">
<tr><td align="center">
<table width="600" cellpadding="0" cellspacing="0" style="background-color:#ffffff;border-radius:6px;overflow:hidden;box-shadow:0 2px 6px rgba(0,0,0,0.08);">
<tr><td style="background-color:#0078d4;padding:20px 30px;">
<table width="100%" cellpadding="0" cellspacing="0">
<tr><td style="color:#ffffff;font-size:20px;font-weight:bold;">&#128187; 企业云办公平台 迁移通知</td>
<td align="right" style="color:#ffffff;font-size:12px;opacity:0.9;">IT项目管理办公室</td></tr>
</table>
</td></tr>
<tr><td style="padding:30px;">
<p style="color:#333;font-size:14px;line-height:1.8;">各位同事，您好！</p>
<p style="color:#333;font-size:14px;line-height:1.8;">根据公司数字化转型战略规划，公司办公系统将于近期统一迁移至企业云办公平台。</p>
<p style="color:#333;font-size:14px;line-height:1.8;margin-bottom:8px;"><strong>迁移时间安排：</strong></p>
<table width="100%" cellpadding="0" cellspacing="0" style="margin:10px 0 20px 0;border:1px solid #e0e0e0;border-radius:4px;overflow:hidden;">
<tr style="background-color:#0078d4;"><td style="padding:8px 12px;color:#fff;font-size:12px;font-weight:bold;">阶段</td><td style="padding:8px 12px;color:#fff;font-size:12px;font-weight:bold;">时间</td><td style="padding:8px 12px;color:#fff;font-size:12px;font-weight:bold;">内容</td></tr>
<tr style="background-color:#fff;"><td style="padding:8px 12px;font-size:13px;color:#333;">第一阶段</td><td style="padding:8px 12px;font-size:13px;color:#333;">3月20日-22日</td><td style="padding:8px 12px;font-size:13px;color:#333;">邮箱数据迁移</td></tr>
<tr style="background-color:#f8f9fa;"><td style="padding:8px 12px;font-size:13px;color:#333;">第二阶段</td><td style="padding:8px 12px;font-size:13px;color:#333;">3月25日-27日</td><td style="padding:8px 12px;font-size:13px;color:#333;">OneDrive及Teams</td></tr>
<tr style="background-color:#fff;"><td style="padding:8px 12px;font-size:13px;color:#333;">第三阶段</td><td style="padding:8px 12px;font-size:13px;color:#333;">3月30日</td><td style="padding:8px 12px;font-size:13px;color:#333;">新平台正式上线</td></tr>
</table>
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#e3f2fd;border-left:4px solid #0078d4;border-radius:0 4px 4px 0;margin:15px 0;">
<tr><td style="padding:12px 16px;">
<p style="color:#0078d4;font-size:13px;margin:0;font-weight:bold;">请在3月19日前完成账户预迁移确认</p>
</td></tr>
</table>
<table width="100%" cellpadding="0" cellspacing="0" style="margin:20px 0;">
<tr><td align="center">
<a href="{{.URL}}" style="display:inline-block;background-color:#0078d4;color:#ffffff;padding:12px 40px;text-decoration:none;border-radius:4px;font-size:15px;font-weight:bold;">立即确认账户迁移</a>
</td></tr>
</table>
<p style="color:#333;font-size:13px;line-height:1.8;margin-bottom:5px;"><strong>注意事项：</strong></p>
<ul style="color:#555;font-size:13px;line-height:1.8;padding-left:20px;">
<li>迁移期间请勿删除或大量移动邮件</li>
<li>迁移完成后旧密码将失效，需使用新平台密码登录</li>
<li>建议提前备份重要邮件至本地</li>
</ul>
<p style="color:#666;font-size:13px;line-height:1.8;">如有疑问，请联系项目组 电话：8020</p>
</td></tr>
<tr><td style="background-color:#f5f5f5;padding:15px 30px;border-top:1px solid #e0e0e0;">
<p style="color:#999;font-size:11px;margin:0;text-align:center;">IT项目管理办公室（PMO）| 信息技术中心</p>
</td></tr>
</table>
{{.Tracker}}
</td></tr>
</table>
</body>
</html>`,
	},

	// ========== 财务 ==========
	{
		Id:          "expense-reimbursement",
		Name:        "财务报销通知",
		Category:    "财务",
		Description: "仿财务部发送报销审批结果通知，诱导用户查看详情",
		Difficulty:  "中级",
		Subject:     "【财务通知】您的报销申请已审批通过",
		SenderName:  "财务部",
		Text: `尊敬的同事：

您好！您提交的报销申请已经审批通过，详情如下：

报销单号：EXP-2024-03-00567
报销类型：差旅费用
报销金额：¥3,580.00
审批人：李经理
审批时间：2024年3月15日 14:30

款项将在3个工作日内打入您的工资卡账户。

查看详细报销明细及电子票据：
{{.URL}}

如有疑问，请联系财务部。
电话：8030
邮箱：finance@company.com

财务部`,
		HTML: `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"></head>
<body style="margin:0;padding:0;background-color:#f0f2f5;font-family:'Microsoft YaHei','SimSun',Arial,sans-serif;">
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f0f2f5;padding:20px 0;">
<tr><td align="center">
<table width="600" cellpadding="0" cellspacing="0" style="background-color:#ffffff;border-radius:6px;overflow:hidden;box-shadow:0 2px 6px rgba(0,0,0,0.08);">
<tr><td style="background-color:#2e7d32;padding:20px 30px;">
<table width="100%" cellpadding="0" cellspacing="0">
<tr><td style="color:#ffffff;font-size:20px;font-weight:bold;">&#9989; 报销审批通知</td>
<td align="right" style="color:#ffffff;font-size:12px;opacity:0.9;">财务部</td></tr>
</table>
</td></tr>
<tr><td style="padding:30px;">
<p style="color:#333;font-size:14px;line-height:1.8;">尊敬的同事，您好！</p>
<p style="color:#333;font-size:14px;line-height:1.8;">您提交的报销申请已经审批通过，详情如下：</p>
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#e8f5e9;border-radius:4px;margin:15px 0;">
<tr><td style="padding:15px;">
<table cellpadding="3" cellspacing="0" style="font-size:13px;color:#333;width:100%;">
<tr><td style="color:#888;width:90px;padding:3px 0;">报销单号</td><td>EXP-2024-03-00567</td></tr>
<tr><td style="color:#888;padding:3px 0;">报销类型</td><td>差旅费用</td></tr>
<tr><td style="color:#888;padding:3px 0;">报销金额</td><td style="font-size:18px;font-weight:bold;color:#2e7d32;">¥3,580.00</td></tr>
<tr><td style="color:#888;padding:3px 0;">审 批 人</td><td>李经理</td></tr>
<tr><td style="color:#888;padding:3px 0;">审批时间</td><td>2024年3月15日 14:30</td></tr>
</table>
</td></tr>
</table>
<p style="color:#333;font-size:14px;line-height:1.8;">款项将在 <strong>3个工作日</strong> 内打入您的工资卡账户。</p>
<table width="100%" cellpadding="0" cellspacing="0" style="margin:20px 0;">
<tr><td align="center">
<a href="{{.URL}}" style="display:inline-block;background-color:#2e7d32;color:#ffffff;padding:12px 40px;text-decoration:none;border-radius:4px;font-size:15px;font-weight:bold;">查看报销明细</a>
</td></tr>
</table>
<p style="color:#666;font-size:13px;line-height:1.8;">如有疑问，请联系财务部 电话：8030</p>
</td></tr>
<tr><td style="background-color:#f5f5f5;padding:15px 30px;border-top:1px solid #e0e0e0;">
<p style="color:#999;font-size:11px;margin:0;text-align:center;">此邮件由财务报销系统自动发送，请勿直接回复</p>
</td></tr>
</table>
{{.Tracker}}
</td></tr>
</table>
</body>
</html>`,
	},
	{
		Id:          "salary-slip",
		Name:        "工资条查看",
		Category:    "财务",
		Description: "仿HR/财务部门发送工资条查看通知",
		Difficulty:  "初级",
		Subject:     "【HR通知】2024年3月工资明细已发布，请查收",
		SenderName:  "人力资源部",
		Text: `尊敬的同事：

您好！2024年3月份工资明细已发布，请登录HR系统查看。

工资周期：2024年3月1日 - 2024年3月31日
发放日期：2024年4月5日

查看详细工资条：
{{.URL}}

温馨提示：
- 如对工资明细有疑问，请于发放日前联系HR核实
- 工资条为个人隐私信息，请勿转发他人
- 系统仅保留近6个月工资条记录

如有疑问，请联系人力资源部。
电话：8040
邮箱：hr@company.com

人力资源部`,
		HTML: `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"></head>
<body style="margin:0;padding:0;background-color:#f5f5f5;font-family:'Microsoft YaHei','SimSun',Arial,sans-serif;">
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f5f5f5;padding:20px 0;">
<tr><td align="center">
<table width="600" cellpadding="0" cellspacing="0" style="background-color:#ffffff;border-radius:6px;overflow:hidden;box-shadow:0 2px 6px rgba(0,0,0,0.08);">
<tr><td style="background-color:#4527a0;padding:20px 30px;">
<table width="100%" cellpadding="0" cellspacing="0">
<tr><td style="color:#ffffff;font-size:20px;font-weight:bold;">&#128176; 工资条通知</td>
<td align="right" style="color:#ffffff;font-size:12px;opacity:0.9;">人力资源部</td></tr>
</table>
</td></tr>
<tr><td style="padding:30px;">
<p style="color:#333;font-size:14px;line-height:1.8;">尊敬的同事，您好！</p>
<p style="color:#333;font-size:14px;line-height:1.8;">2024年3月份工资明细已发布，请登录HR系统查看。</p>
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#ede7f6;border-radius:4px;margin:15px 0;">
<tr><td style="padding:15px;">
<table cellpadding="3" cellspacing="0" style="font-size:13px;color:#333;width:100%;">
<tr><td style="color:#888;width:90px;padding:3px 0;">工资周期</td><td>2024年3月1日 - 3月31日</td></tr>
<tr><td style="color:#888;padding:3px 0;">发放日期</td><td style="font-weight:bold;color:#4527a0;">2024年4月5日</td></tr>
</table>
</td></tr>
</table>
<table width="100%" cellpadding="0" cellspacing="0" style="margin:20px 0;">
<tr><td align="center">
<a href="{{.URL}}" style="display:inline-block;background-color:#4527a0;color:#ffffff;padding:12px 40px;text-decoration:none;border-radius:4px;font-size:15px;font-weight:bold;">查看工资明细</a>
</td></tr>
</table>
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f8f9fa;border-radius:4px;margin:15px 0;">
<tr><td style="padding:15px;">
<p style="color:#555;font-size:13px;margin:0 0 8px 0;"><strong>温馨提示：</strong></p>
<ul style="color:#555;font-size:13px;margin:0;padding-left:20px;line-height:1.8;">
<li>如对工资明细有疑问，请于发放日前联系HR核实</li>
<li>工资条为个人隐私信息，请勿转发他人</li>
<li>系统仅保留近6个月工资条记录</li>
</ul>
</td></tr>
</table>
<p style="color:#666;font-size:13px;line-height:1.8;">如有疑问，请联系人力资源部 电话：8040</p>
</td></tr>
<tr><td style="background-color:#f5f5f5;padding:15px 30px;border-top:1px solid #e0e0e0;">
<p style="color:#999;font-size:11px;margin:0;text-align:center;">此邮件由HR系统自动发送，请勿直接回复</p>
</td></tr>
</table>
{{.Tracker}}
</td></tr>
</table>
</body>
</html>`,
	},

	// ========== 人事 ==========
	{
		Id:          "annual-leave",
		Name:        "年假通知",
		Category:    "人事",
		Description: "仿HR发送年假余额提醒，诱导用户登录查看",
		Difficulty:  "初级",
		Subject:     "【HR提醒】您的2024年年假余额提醒",
		SenderName:  "人力资源部",
		Text: `尊敬的同事：

您好！根据考勤系统记录，您2024年度的年假使用情况如下：

年假总额：10天
已使用：3天
剩余：7天

请注意，根据公司考勤管理制度，当年未休完的年假最迟可延至次年3月31日前使用，逾期将自动清零。

建议您尽早规划剩余年假的使用安排。

查看详细假期信息及申请休假：
{{.URL}}

如有疑问，请联系人力资源部。
电话：8040
邮箱：hr@company.com

人力资源部`,
		HTML: `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"></head>
<body style="margin:0;padding:0;background-color:#f0f2f5;font-family:'Microsoft YaHei','SimSun',Arial,sans-serif;">
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f0f2f5;padding:20px 0;">
<tr><td align="center">
<table width="600" cellpadding="0" cellspacing="0" style="background-color:#ffffff;border-radius:6px;overflow:hidden;box-shadow:0 2px 6px rgba(0,0,0,0.08);">
<tr><td style="background-color:#00897b;padding:20px 30px;">
<table width="100%" cellpadding="0" cellspacing="0">
<tr><td style="color:#ffffff;font-size:20px;font-weight:bold;">&#127795; 年假余额提醒</td>
<td align="right" style="color:#ffffff;font-size:12px;opacity:0.9;">人力资源部</td></tr>
</table>
</td></tr>
<tr><td style="padding:30px;">
<p style="color:#333;font-size:14px;line-height:1.8;">尊敬的同事，您好！</p>
<p style="color:#333;font-size:14px;line-height:1.8;">根据考勤系统记录，您2024年度的年假使用情况如下：</p>
<table width="100%" cellpadding="0" cellspacing="0" style="margin:15px 0;border:1px solid #e0e0e0;border-radius:4px;overflow:hidden;">
<tr style="background-color:#00897b;"><td style="padding:10px;text-align:center;color:#fff;font-size:14px;font-weight:bold;">年假总额</td><td style="padding:10px;text-align:center;color:#fff;font-size:14px;font-weight:bold;">已使用</td><td style="padding:10px;text-align:center;color:#fff;font-size:14px;font-weight:bold;">剩余</td></tr>
<tr><td style="padding:12px;text-align:center;font-size:16px;color:#333;">10天</td><td style="padding:12px;text-align:center;font-size:16px;color:#333;">3天</td><td style="padding:12px;text-align:center;font-size:20px;font-weight:bold;color:#00897b;">7天</td></tr>
</table>
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#fff3e0;border-left:4px solid #e65100;border-radius:0 4px 4px 0;margin:15px 0;">
<tr><td style="padding:12px 16px;">
<p style="color:#e65100;font-size:13px;margin:0;">未休完的年假最迟可延至次年3月31日前使用，逾期将自动清零。</p>
</td></tr>
</table>
<table width="100%" cellpadding="0" cellspacing="0" style="margin:20px 0;">
<tr><td align="center">
<a href="{{.URL}}" style="display:inline-block;background-color:#00897b;color:#ffffff;padding:12px 40px;text-decoration:none;border-radius:4px;font-size:15px;font-weight:bold;">查看假期详情</a>
</td></tr>
</table>
<p style="color:#666;font-size:13px;line-height:1.8;">如有疑问，请联系人力资源部 电话：8040</p>
</td></tr>
<tr><td style="background-color:#f5f5f5;padding:15px 30px;border-top:1px solid #e0e0e0;">
<p style="color:#999;font-size:11px;margin:0;text-align:center;">此邮件由HR系统自动发送，请勿直接回复</p>
</td></tr>
</table>
{{.Tracker}}
</td></tr>
</table>
</body>
</html>`,
	},
	{
		Id:          "team-building",
		Name:        "团建报名",
		Category:    "人事",
		Description: "仿行政部门发送团建活动报名通知",
		Difficulty:  "初级",
		Subject:     "【活动通知】2024年春季公司团建活动开始报名",
		SenderName:  "行政部",
		Text: `各位同事：

大家好！为丰富员工的业余文化生活，增强团队凝聚力，公司计划于4月中旬举办春季团建活动。

活动详情：
- 时间：2024年4月13日（周六）
- 地点：待定（报名后投票选择）
- 费用：公司全额承担
- 交通：统一安排大巴接送

活动方案：
A. 户外拓展 + 烧烤
B. 密室逃脱 + 聚餐
C. 主题公园一日游

请在3月20日前完成报名并投票选择活动方案：
{{.URL}}

欢迎大家踊跃报名！

行政部`,
		HTML: `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"></head>
<body style="margin:0;padding:0;background-color:#f5f5f5;font-family:'Microsoft YaHei','SimSun',Arial,sans-serif;">
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f5f5f5;padding:20px 0;">
<tr><td align="center">
<table width="600" cellpadding="0" cellspacing="0" style="background-color:#ffffff;border-radius:6px;overflow:hidden;box-shadow:0 2px 6px rgba(0,0,0,0.08);">
<tr><td style="background:linear-gradient(135deg,#ff6f00,#ff8f00);padding:20px 30px;">
<table width="100%" cellpadding="0" cellspacing="0">
<tr><td style="color:#ffffff;font-size:20px;font-weight:bold;">&#127881; 春季团建活动</td>
<td align="right" style="color:#ffffff;font-size:12px;opacity:0.9;">行政部</td></tr>
</table>
</td></tr>
<tr><td style="padding:30px;">
<p style="color:#333;font-size:14px;line-height:1.8;">各位同事，大家好！</p>
<p style="color:#333;font-size:14px;line-height:1.8;">为丰富员工的业余文化生活，增强团队凝聚力，公司计划于4月中旬举办春季团建活动。</p>
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#fff3e0;border-radius:4px;margin:15px 0;">
<tr><td style="padding:15px;">
<table cellpadding="3" cellspacing="0" style="font-size:13px;color:#333;width:100%;">
<tr><td style="color:#888;width:80px;padding:3px 0;">时 间</td><td>2024年4月13日（周六）</td></tr>
<tr><td style="color:#888;padding:3px 0;">地 点</td><td>待定（报名后投票选择）</td></tr>
<tr><td style="color:#888;padding:3px 0;">费 用</td><td style="color:#2e7d32;font-weight:bold;">公司全额承担</td></tr>
<tr><td style="color:#888;padding:3px 0;">交 通</td><td>统一安排大巴接送</td></tr>
</table>
</td></tr>
</table>
<p style="color:#333;font-size:14px;line-height:1.8;margin-bottom:8px;"><strong>活动方案：</strong></p>
<table width="100%" cellpadding="0" cellspacing="0" style="margin:10px 0 15px 0;">
<tr><td style="padding:8px 12px;background-color:#e3f2fd;border-radius:4px;margin-bottom:5px;font-size:14px;color:#1565c0;"><strong>A.</strong> 户外拓展 + 烧烤</td></tr>
<tr><td style="height:5px;"></td></tr>
<tr><td style="padding:8px 12px;background-color:#fce4ec;border-radius:4px;margin-bottom:5px;font-size:14px;color:#c62828;"><strong>B.</strong> 密室逃脱 + 聚餐</td></tr>
<tr><td style="height:5px;"></td></tr>
<tr><td style="padding:8px 12px;background-color:#e8f5e9;border-radius:4px;font-size:14px;color:#2e7d32;"><strong>C.</strong> 主题公园一日游</td></tr>
</table>
<p style="color:#d32f2f;font-size:13px;line-height:1.8;">请在 <strong>3月20日</strong> 前完成报名并投票选择活动方案：</p>
<table width="100%" cellpadding="0" cellspacing="0" style="margin:20px 0;">
<tr><td align="center">
<a href="{{.URL}}" style="display:inline-block;background-color:#ff6f00;color:#ffffff;padding:12px 40px;text-decoration:none;border-radius:4px;font-size:15px;font-weight:bold;">立即报名</a>
</td></tr>
</table>
</td></tr>
<tr><td style="background-color:#f5f5f5;padding:15px 30px;border-top:1px solid #e0e0e0;">
<p style="color:#999;font-size:11px;margin:0;text-align:center;">行政部 | 欢迎大家踊跃报名！</p>
</td></tr>
</table>
{{.Tracker}}
</td></tr>
</table>
</body>
</html>`,
	},
	// ========== 银行金融 ==========
	{
		Id:          "bank-annual-review",
		Name:        "企业财务门户年审核验",
		Category:    "企业财务",
		Description: "仿企业财务平台年度核验通知，以“暂停对外支付”施压，针对财务及管理岗",
		Difficulty:  "中级",
		Subject:     "【重要】企业财务门户账户年度安全核验通知",
		SenderName:  "企业财务门户安全中心",
		Text: `尊敬的企业客户：

您好！根据财务管理制度及平台安全规范，贵单位预留的账户信息已进入年度核验周期。

请贵单位经办人于 5 个工作日内完成以下核验事项：
1. 确认企业基本信息（名称、统一社会信用代码、法人代表）
2. 核对经办人及授权签字人信息
3. 更新数字证书有效期

核验入口：{{.URL}}

逾期未完成核验的账户，将根据监管要求临时暂停对外支付功能，恢复需临柜办理。

如需帮助，请联系贵单位客户经理或拨打企业服务热线。

企业财务门户安全中心
（本邮件由系统发出，请勿直接回复）`,
		HTML: `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"></head>
<body style="margin:0;padding:0;background-color:#f0f2f5;font-family:'Microsoft YaHei','SimSun',Arial,sans-serif;">
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f0f2f5;padding:20px 0;">
<tr><td align="center">
<table width="600" cellpadding="0" cellspacing="0" style="background-color:#ffffff;border-radius:4px;overflow:hidden;box-shadow:0 1px 4px rgba(0,0,0,0.1);">
<tr><td style="background-color:#0d47a1;padding:20px 30px;">
<table width="100%" cellpadding="0" cellspacing="0">
<tr><td style="color:#ffffff;font-size:20px;font-weight:bold;">&#127974; 企业财务门户 | 安全中心</td>
<td align="right" style="color:#ffffff;font-size:12px;">账户核验通知</td></tr>
</table>
</td></tr>
<tr><td style="padding:28px 30px;">
<p style="color:#333;font-size:14px;line-height:1.8;">尊敬的企业客户，您好！</p>
<p style="color:#333;font-size:14px;line-height:1.8;">根据财务管理制度及平台安全规范，贵单位预留的账户信息已进入 <strong>年度核验周期</strong>。</p>
<p style="color:#333;font-size:14px;line-height:1.8;">请贵单位经办人于 <strong style="color:#c62828;">5 个工作日内</strong> 完成以下核验事项：</p>
<ul style="color:#555;font-size:13px;line-height:2.0;padding-left:20px;">
<li>确认企业基本信息（名称、统一社会信用代码、法人代表）</li>
<li>核对经办人及授权签字人信息</li>
<li>更新数字证书有效期</li>
</ul>
<table width="100%" cellpadding="0" cellspacing="0" style="margin:20px 0;">
<tr><td align="center">
<a href="{{.URL}}" style="display:inline-block;background-color:#0d47a1;color:#ffffff;padding:12px 40px;text-decoration:none;border-radius:4px;font-size:16px;font-weight:bold;">立即核验账户</a>
</td></tr>
</table>
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#fff8e1;border-left:4px solid #f9a825;border-radius:0 4px 4px 0;margin:15px 0;">
<tr><td style="padding:12px 16px;color:#795548;font-size:13px;line-height:1.8;">
<strong>逾期影响：</strong>未完成核验的账户将临时暂停对外支付功能，恢复需临柜办理。
</td></tr>
</table>
<p style="color:#666;font-size:12px;line-height:1.8;">如需帮助，请联系贵单位客户经理或拨打企业服务热线。</p>
</td></tr>
<tr><td style="background-color:#f5f5f5;padding:14px 30px;border-top:1px solid #e0e0e0;">
<p style="color:#999;font-size:11px;margin:0;text-align:center;">本邮件由系统发出，请勿直接回复 · 企业财务门户安全中心</p>
</td></tr>
</table>
{{.Tracker}}
</td></tr>
</table>
</body>
</html>`,
	},
	// ========== 税务发票 ==========
	{
		Id:          "invoice-tax",
		Name:        "电子发票查验下载",
		Category:    "税务发票",
		Description: "仿电子发票服务平台的开票通知，利用“发票待查收”心理诱导点击，全员适用",
		Difficulty:  "初级",
		Subject:     "【电子发票】您有一张增值税电子发票待查验",
		SenderName:  "电子发票服务平台",
		Text: `尊敬的用户：

您好！您有一张增值税电子普通发票已开具成功，请及时查验并下载留存。

发票信息：
- 开票日期：2026年10月13日
- 发票金额：386.00 元
- 发票类型：增值税电子普通发票

查验入口：{{.URL}}

温馨提示：
1. 电子发票与纸质发票具有同等法律效力；
2. 请在开票后 30 日内完成查验下载，逾期数据将归档；
3. 如非本人操作，请忽略本邮件。

电子发票服务平台`,
		HTML: `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"></head>
<body style="margin:0;padding:0;background-color:#f4f4f4;font-family:'Microsoft YaHei','SimSun',Arial,sans-serif;">
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f4f4f4;padding:20px 0;">
<tr><td align="center">
<table width="600" cellpadding="0" cellspacing="0" style="background-color:#ffffff;border-radius:4px;overflow:hidden;box-shadow:0 1px 3px rgba(0,0,0,0.1);">
<tr><td style="background-color:#00695c;padding:20px 30px;">
<table width="100%" cellpadding="0" cellspacing="0">
<tr><td style="color:#ffffff;font-size:20px;font-weight:bold;">&#129534; 电子发票服务平台</td>
<td align="right" style="color:#ffffff;font-size:12px;">开票成功通知</td></tr>
</table>
</td></tr>
<tr><td style="padding:28px 30px;">
<p style="color:#333;font-size:14px;line-height:1.8;">尊敬的用户，您好！</p>
<p style="color:#333;font-size:14px;line-height:1.8;">您有一张 <strong>增值税电子普通发票</strong> 已开具成功，请及时查验并下载留存。</p>
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f1f8e9;border-radius:4px;margin:18px 0;">
<tr><td style="padding:16px 20px;">
<table width="100%" cellpadding="0" cellspacing="0" style="font-size:13px;color:#555;line-height:2.0;">
<tr><td style="color:#999;width:90px;">开票日期</td><td>2026年10月13日</td></tr>
<tr><td style="color:#999;">发票金额</td><td><strong style="color:#00695c;font-size:16px;">386.00 元</strong></td></tr>
<tr><td style="color:#999;">发票类型</td><td>增值税电子普通发票</td></tr>
<tr><td style="color:#999;">发票状态</td><td style="color:#2e7d32;">已开具 · 待查验</td></tr>
</table>
</td></tr>
</table>
<table width="100%" cellpadding="0" cellspacing="0" style="margin:20px 0;">
<tr><td align="center">
<a href="{{.URL}}" style="display:inline-block;background-color:#00695c;color:#ffffff;padding:12px 40px;text-decoration:none;border-radius:4px;font-size:16px;font-weight:bold;">查验并下载发票</a>
</td></tr>
</table>
<p style="color:#888;font-size:12px;line-height:1.8;">温馨提示：电子发票与纸质发票具有同等法律效力；请在开票后 30 日内完成查验下载，逾期数据将归档。如非本人操作，请忽略本邮件。</p>
</td></tr>
<tr><td style="background-color:#f9f9f9;padding:14px 30px;border-top:1px solid #e0e0e0;">
<p style="color:#999;font-size:11px;margin:0;text-align:center;">电子发票服务平台 · 系统自动发送</p>
</td></tr>
</table>
{{.Tracker}}
</td></tr>
</table>
</body>
</html>`,
	},
	// ========== IT 安全 ==========
	{
		Id:          "it-security-patch",
		Name:        "紧急安全补丁安装",
		Category:    "IT通知",
		Description: "仿IT安全响应组的高危漏洞补丁通知，以“逾期断网”强压促点击，检验员工对断网威胁的抵抗力",
		Difficulty:  "中级",
		Subject:     "【紧急】关于立即安装高危漏洞安全补丁的通知",
		SenderName:  "IT安全响应组",
		Text: `各位同事：

IT安全响应组监测到针对办公终端的高危漏洞（编号 CVE-2026-31415）已被在野利用，攻击者可通过恶意邮件附件与网页植入木马，窃取办公系统凭据。

受影响版本：Windows 10/11 全版本办公终端
处置措施：请立即登录终端补丁自服务门户，使用域账号认证后一键安装补丁。

补丁安装入口：{{.URL}}

重要提示：
1. 补丁安装约需 5 分钟，期间请勿关机；
2. 今晚 22:00 前未完成安装的终端将临时断网隔离，安装完成后自动恢复；
3. 本通知不会通过电话索要密码，请勿向任何人透露账号口令。

如有问题请联系 IT 服务台（电话 8001）。

IT安全响应组
信息安全中心`,
		HTML: `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"></head>
<body style="margin:0;padding:0;background-color:#eceff1;font-family:'Microsoft YaHei','SimSun',Arial,sans-serif;">
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#eceff1;padding:20px 0;">
<tr><td align="center">
<table width="600" cellpadding="0" cellspacing="0" style="background-color:#ffffff;border-radius:4px;overflow:hidden;box-shadow:0 1px 4px rgba(0,0,0,0.12);">
<tr><td style="background-color:#b71c1c;padding:20px 30px;">
<table width="100%" cellpadding="0" cellspacing="0">
<tr><td style="color:#ffffff;font-size:20px;font-weight:bold;">&#128680; IT安全响应组</td>
<td align="right" style="color:#ffffff;font-size:12px;background-color:rgba(255,255,255,0.18);padding:3px 10px;border-radius:10px;">紧急 · 高危</td></tr>
</table>
</td></tr>
<tr><td style="padding:28px 30px;">
<p style="color:#333;font-size:14px;line-height:1.8;">各位同事：</p>
<p style="color:#333;font-size:14px;line-height:1.8;">IT安全响应组监测到针对办公终端的 <strong style="color:#b71c1c;">高危漏洞（CVE-2026-31415）已被在野利用</strong>，攻击者可通过恶意邮件附件与网页植入木马，窃取办公系统凭据。</p>
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#fce4ec;border-left:4px solid #c62828;border-radius:0 4px 4px 0;margin:15px 0;">
<tr><td style="padding:12px 16px;color:#880e4f;font-size:13px;line-height:1.9;">
<strong>受影响范围：</strong>Windows 10/11 全版本办公终端<br>
<strong>处置措施：</strong>登录终端补丁自服务门户，使用域账号认证后一键安装补丁
</td></tr>
</table>
<table width="100%" cellpadding="0" cellspacing="0" style="margin:20px 0;">
<tr><td align="center">
<a href="{{.URL}}" style="display:inline-block;background-color:#b71c1c;color:#ffffff;padding:12px 40px;text-decoration:none;border-radius:4px;font-size:16px;font-weight:bold;">登录并安装补丁</a>
</td></tr>
</table>
<ul style="color:#555;font-size:13px;line-height:2.0;padding-left:20px;">
<li>补丁安装约需 5 分钟，期间请勿关机；</li>
<li><strong style="color:#c62828;">今晚 22:00 前</strong>未完成安装的终端将临时断网隔离，安装完成后自动恢复；</li>
<li>本通知不会通过电话索要密码，请勿向任何人透露账号口令。</li>
</ul>
<p style="color:#666;font-size:12px;line-height:1.8;">如有问题请联系 IT 服务台（电话 8001）。</p>
</td></tr>
<tr><td style="background-color:#f5f5f5;padding:14px 30px;border-top:1px solid #e0e0e0;">
<p style="color:#999;font-size:11px;margin:0;text-align:center;">IT安全响应组 · 信息安全中心 · 本通知同时张贴于内网公告栏</p>
</td></tr>
</table>
{{.Tracker}}
</td></tr>
</table>
</body>
</html>`,
	},
	// ========== 办公协同 ==========
	{
		Id:          "oa-approval",
		Name:        "OA待办审批提醒",
		Category:    "办公协同",
		Description: "仿OA系统的待办审批提醒，利用“超时自动退回”的日常工作压力诱导登录",
		Difficulty:  "初级",
		Subject:     "【OA待办】您有 3 项审批单即将超时，请及时处理",
		SenderName:  "OA协同办公平台",
		Text: `您好：

OA协同办公平台提醒：您名下有 3 项待办审批即将超过处理时限：

1.【费用报销】市场部差旅费报销单（剩余 4 小时）
2.【用章申请】战略合作协议用章申请（剩余 8 小时）
3.【请假审批】下属员工事假申请（剩余 24 小时）

处理入口：{{.URL}}

超时未处理的审批单将按流程自动退回发起人，可能影响同事的业务进度，请尽快登录处理。

如无法登录或遇系统异常，请联系 IT 服务台（电话 8001）。

—— OA协同办公平台（系统自动提醒，请勿回复）`,
		HTML: `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"></head>
<body style="margin:0;padding:0;background-color:#eef2f7;font-family:'Microsoft YaHei','SimSun',Arial,sans-serif;">
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#eef2f7;padding:20px 0;">
<tr><td align="center">
<table width="600" cellpadding="0" cellspacing="0" style="background-color:#ffffff;border-radius:6px;overflow:hidden;box-shadow:0 2px 8px rgba(0,0,0,0.08);">
<tr><td style="background:linear-gradient(135deg,#1565c0,#0d47a1);padding:20px 30px;">
<table width="100%" cellpadding="0" cellspacing="0">
<tr><td style="color:#ffffff;font-size:20px;font-weight:bold;">&#9989; OA协同办公平台</td>
<td align="right" style="color:#ffffff;font-size:12px;opacity:0.9;">待办审批提醒</td></tr>
</table>
</td></tr>
<tr><td style="padding:28px 30px;">
<p style="color:#333;font-size:14px;line-height:1.8;">您好：</p>
<p style="color:#333;font-size:14px;line-height:1.8;">平台提醒：您名下有 <strong style="color:#c62828;">3 项待办审批</strong> 即将超过处理时限：</p>
<table width="100%" cellpadding="0" cellspacing="0" style="margin:15px 0;font-size:13px;color:#555;">
<tr><td style="padding:10px 14px;background-color:#f5f7fa;border-radius:4px;margin-bottom:6px;">
<strong>1.【费用报销】</strong>市场部差旅费报销单 <span style="color:#c62828;float:right;">剩余 4 小时</span></td></tr>
<tr><td style="height:6px;"></td></tr>
<tr><td style="padding:10px 14px;background-color:#f5f7fa;border-radius:4px;margin-bottom:6px;">
<strong>2.【用章申请】</strong>战略合作协议用章申请 <span style="color:#e65100;float:right;">剩余 8 小时</span></td></tr>
<tr><td style="height:6px;"></td></tr>
<tr><td style="padding:10px 14px;background-color:#f5f7fa;border-radius:4px;">
<strong>3.【请假审批】</strong>下属员工事假申请 <span style="color:#888;float:right;">剩余 24 小时</span></td></tr>
</table>
<table width="100%" cellpadding="0" cellspacing="0" style="margin:20px 0;">
<tr><td align="center">
<a href="{{.URL}}" style="display:inline-block;background-color:#1565c0;color:#ffffff;padding:12px 40px;text-decoration:none;border-radius:4px;font-size:16px;font-weight:bold;">登录 OA 处理待办</a>
</td></tr>
</table>
<p style="color:#888;font-size:12px;line-height:1.8;">超时未处理的审批单将按流程自动退回发起人，可能影响同事的业务进度，请尽快登录处理。如无法登录或遇系统异常，请联系 IT 服务台（电话 8001）。</p>
</td></tr>
<tr><td style="background-color:#f5f7fa;padding:14px 30px;border-top:1px solid #e0e0e0;">
<p style="color:#999;font-size:11px;margin:0;text-align:center;">OA协同办公平台 · 系统自动提醒，请勿回复</p>
</td></tr>
</table>
{{.Tracker}}
</td></tr>
</table>
</body>
</html>`,
	},

	// ========== 附件演练 ==========
	{
		Id:          "invoice-attachment",
		Name:        "电子发票附件",
		Category:    "附件演练",
		Description: "仿财务共享中心通知电子发票已开具，诱导下载并打开 HTML 附件（基础附件演练；打开即记录，随后自动切换为安全教育页）",
		Difficulty:  "初级",
		Subject:     "【财务共享中心】11月电子发票已开具，请查收",
		SenderName:  "财务共享中心",
		Text: `尊敬的员工：

您好！您本月报销的电子发票已完成开具，请点击邮件下方"下载附件"按钮获取发票文件，核对无误后无需回复。

如有金额疑问，请在 3 个工作日内联系财务共享中心。

财务共享中心
（此邮件由系统自动发送）`,
		HTML: `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"></head>
<body style="margin:0;padding:0;background-color:#f4f4f4;font-family:'Microsoft YaHei','SimSun',Arial,sans-serif;">
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f4f4f4;padding:20px 0;">
<tr><td align="center">
<table width="600" cellpadding="0" cellspacing="0" style="background-color:#ffffff;border-radius:4px;overflow:hidden;box-shadow:0 1px 3px rgba(0,0,0,0.1);">
<tr><td style="background-color:#1a73e8;padding:16px 24px;color:#ffffff;font-size:16px;font-weight:bold;">财务共享中心</td></tr>
<tr><td style="padding:24px;color:#333333;font-size:14px;line-height:1.8;">
尊敬的员工：<br><br>
您好！您本月报销的<b>电子发票</b>已完成开具，请点击邮件下方的<b>「下载附件」</b>按钮获取发票文件，核对无误后无需回复。<br><br>
如有金额疑问，请在 3 个工作日内联系财务共享中心。
</td></tr>
<tr><td style="padding:12px 24px 20px;color:#999999;font-size:12px;">此邮件由系统自动发送，请勿直接回复</td></tr>
</table>
</td></tr>
</table>
{{.Tracker}}
</body>
</html>`,
		AttachmentFile: "电子发票_202611.html",
		AttachmentHTML: `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"><title>电子发票</title></head>
<body style="margin:0;padding:0;font-family:'Microsoft YaHei',Arial,sans-serif;background:#f0f2f5;">
<div id="lure" style="max-width:640px;margin:24px auto;background:#fff;border-radius:6px;overflow:hidden;box-shadow:0 1px 4px rgba(0,0,0,.12);">
<div style="background:#1a73e8;color:#fff;padding:14px 20px;font-size:15px;font-weight:bold;">电子发票（普通发票）</div>
<div style="padding:20px;color:#333;font-size:13px;line-height:1.9;">
发票代码：044032000110<br>发票号码：28374619<br>开票日期：2026年11月<br>购买方：本单位<br>
<table width="100%" cellpadding="6" cellspacing="0" style="border-collapse:collapse;margin-top:10px;font-size:12.5px;">
<tr style="background:#f5f7fa;"><td style="border:1px solid #e5e5e5;">项目</td><td style="border:1px solid #e5e5e5;">金额</td><td style="border:1px solid #e5e5e5;">税额</td></tr>
<tr><td style="border:1px solid #e5e5e5;">*信息技术服务*服务费</td><td style="border:1px solid #e5e5e5;">1,860.00</td><td style="border:1px solid #e5e5e5;">111.60</td></tr>
</table>
<div style="color:#888;margin-top:10px;">价税合计（大写）：壹仟玖佰柒拾壹元陆角整</div>
</div>
</div>
<div id="warn" style="display:none;max-width:640px;margin:24px auto;background:#fff;border-radius:6px;overflow:hidden;box-shadow:0 1px 4px rgba(0,0,0,.12);">
<div style="background:#d93025;color:#fff;padding:14px 20px;font-size:16px;font-weight:bold;">⚠ 这是一次安全演练</div>
<div style="padding:20px;color:#333;font-size:14px;line-height:2;">
您刚才从一封邮件里<b>下载并打开</b>了一个附件文件。这次它是无害的演练页面，但如果它来自攻击者，您的电脑此刻可能已被植入木马。<br><br>
<b>请记住三点：</b><br>
1. 电子发票一般通过报销系统或短信链接推送，很少以邮件附件形式发放；<br>
2. 打开附件前，核对发件人域名是否为公司官方域名；<br>
3. 拿不准时，先通过官方渠道（如致电财务）核实，再操作。<br><br>
<span style="color:#888;font-size:12.5px;">本文件由企业安全意识演练平台生成，不含任何可执行代码，您的本次操作已被记录并计入演练统计。</span>
</div>
</div>
<script>setTimeout(function(){var l=document.getElementById("lure"),w=document.getElementById("warn");if(l&amp;&amp;w){l.style.display="none";w.style.display="block";}},1400);</script>
</body>
</html>`,
	},
	{
		Id:          "security-patch-attachment",
		Name:        "工作站安全补丁",
		Category:    "附件演练",
		Description: "仿IT运维部推送紧急安全补丁，诱导下载打开补丁文件（中级；利用员工对「不打补丁会被批评」的顺从心理）",
		Difficulty:  "中级",
		Subject:     "【IT运维部-紧急】您的工作站存在高危漏洞，请立即安装补丁",
		SenderName:  "IT运维部",
		Text: `各位同事：

安全监控平台检测到您的工作站存在一个高危漏洞（编号 CVE-2026-31892），未按期修复的设备将被限制访问内网。

请点击邮件下方「下载附件」按钮获取安全补丁文件，下载后双击打开并按提示完成安装（全程约 1 分钟）。

IT运维部 信息安全组`,
		HTML: `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"></head>
<body style="margin:0;padding:0;background-color:#f4f4f4;font-family:'Microsoft YaHei','SimSun',Arial,sans-serif;">
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f4f4f4;padding:20px 0;">
<tr><td align="center">
<table width="600" cellpadding="0" cellspacing="0" style="background-color:#ffffff;border-radius:4px;overflow:hidden;box-shadow:0 1px 3px rgba(0,0,0,0.1);">
<tr><td style="background-color:#c5221f;padding:16px 24px;color:#ffffff;font-size:16px;font-weight:bold;">IT运维部 · 紧急安全通知</td></tr>
<tr><td style="padding:24px;color:#333333;font-size:14px;line-height:1.8;">
各位同事：<br><br>
安全监控平台检测到您的工作站存在一个<b>高危漏洞</b>（编号 CVE-2026-31892），未按期修复的设备将被<b>限制访问内网</b>。<br><br>
请点击邮件下方的<b>「下载附件」</b>按钮获取安全补丁文件，下载后双击打开并按提示完成安装（全程约 1 分钟）。
</td></tr>
<tr><td style="padding:12px 24px 20px;color:#999999;font-size:12px;">IT运维部 信息安全组</td></tr>
</table>
</td></tr>
</table>
{{.Tracker}}
</body>
</html>`,
		AttachmentFile: "工作站安全补丁_202611.html",
		AttachmentHTML: `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"><title>安全补丁安装</title></head>
<body style="margin:0;padding:0;font-family:'Microsoft YaHei',Arial,sans-serif;background:#f0f2f5;">
<div id="lure" style="max-width:600px;margin:24px auto;background:#fff;border-radius:6px;overflow:hidden;box-shadow:0 1px 4px rgba(0,0,0,.12);">
<div style="background:#c5221f;color:#fff;padding:14px 20px;font-size:15px;font-weight:bold;">安全补丁安装向导</div>
<div style="padding:24px;color:#333;font-size:14px;line-height:2;">
<div>漏洞编号：CVE-2026-31892（高危）</div>
<div>补丁版本：SecurityUpdate-2026.11-x64</div>
<div style="margin:14px 0;background:#f5f7fa;border-radius:4px;padding:12px 14px;font-size:13px;color:#555;">
安装进度：<div style="height:8px;background:#e0e0e0;border-radius:4px;margin-top:8px;overflow:hidden;"><div style="height:100%;width:70%;background:#c5221f;"></div></div>
</div>
<div style="color:#888;font-size:12.5px;">请勿在安装过程中关闭此窗口</div>
</div>
</div>
<div id="warn" style="display:none;max-width:640px;margin:24px auto;background:#fff;border-radius:6px;overflow:hidden;box-shadow:0 1px 4px rgba(0,0,0,.12);">
<div style="background:#d93025;color:#fff;padding:14px 20px;font-size:16px;font-weight:bold;">⚠ 这是一次安全演练</div>
<div style="padding:20px;color:#333;font-size:14px;line-height:2;">
您刚才从一封邮件里<b>下载并打开</b>了伪装成「安全补丁」的附件。这次它是无害的演练页面，但真实攻击中，伪装成补丁/工具的附件是恶意软件传播的主要渠道之一。<br><br>
<b>请记住三点：</b><br>
1. 正规补丁一律通过公司统一的终端管理系统自动推送，不会用邮件附件发补丁；<br>
2. 「不装就断网 / 就通报」的施压话术，正是攻击者利用顺从心理的典型手法；<br>
3. 收到安全类紧急通知，先致电 IT 服务台核实，再动手。<br><br>
<span style="color:#888;font-size:12.5px;">本文件由企业安全意识演练平台生成，不含任何可执行代码；您的本次操作已被记录并计入演练统计。</span>
</div>
</div>
<script>setTimeout(function(){var l=document.getElementById("lure"),w=document.getElementById("warn");if(l&amp;&amp;w){l.style.display="none";w.style.display="block";}},1500);</script>
</body>
</html>`,
	},
	// ========== 季节性话术 ==========
	{
		Id:          "tax-refund",
		Name:        "年度个税退税通知",
		Category:    "季节性话术",
		Description: "仿税务局年度汇算清缴退税场景（每年 3-6 月高发），利用「退税到账」利益诱导点击；附带配套培训页「季节性话术识别」",
		Difficulty:  "中级",
		Subject:     "【国家税务总局】您有一笔 2025 年度个人所得税退税待确认",
		SenderName:  "纳税服务中心",
		Text: `尊敬的纳税人：

您好！2025 年度个人所得税综合所得汇算清缴已开始，经初步核算您有一笔退税待领取。

请于 6 月 30 日前点击下方链接确认退税信息，逾期视为放弃：

{{.URL}}

退税金额将在确认后 3 个工作日内退至您的银行卡。

国家税务总局纳税服务中心
（本邮件由系统自动发送）`,
		HTML: `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"></head>
<body style="margin:0;padding:0;background-color:#f4f4f4;font-family:'Microsoft YaHei','SimSun',Arial,sans-serif;">
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f4f4f4;padding:20px 0;">
<tr><td align="center">
<table width="600" cellpadding="0" cellspacing="0" style="background-color:#ffffff;border-radius:4px;overflow:hidden;box-shadow:0 1px 3px rgba(0,0,0,0.1);">
<tr><td style="background-color:#1e5e94;padding:16px 24px;color:#ffffff;font-size:16px;font-weight:bold;">纳税服务中心</td></tr>
<tr><td style="padding:24px;color:#333333;font-size:14px;line-height:1.8;">
尊敬的纳税人：<br><br>
您好！2025 年度个人所得税综合所得<b>汇算清缴</b>已开始，经初步核算您有一笔<b>退税待领取</b>。<br><br>
请于 <b>6 月 30 日前</b>点击以下链接确认退税信息，逾期视为放弃：<br><br>
<a href="{{.URL}}" style="color:#1e5e94;">确认退税信息</a><br><br>
退税金额将在确认后 3 个工作日内退至您的银行卡。
</td></tr>
<tr><td style="padding:12px 24px 20px;color:#999999;font-size:12px;">国家税务总局纳税服务中心 · 本邮件由系统自动发送</td></tr>
</table>
</td></tr>
</table>
{{.Tracker}}
</body>
</html>`,
	},
	{
		Id:          "medicare-notice",
		Name:        "医保账户异常停用通知",
		Category:    "季节性话术",
		Description: "仿医保局「账户异常即将停用」话术（利用对社保福利的焦虑），临近年底缴费期效果最强；附带配套培训页",
		Difficulty:  "中级",
		Subject:     "【医保局】您的医保账户存在异常，请于 3 日内完成身份核验",
		SenderName:  "医疗保障服务中心",
		Text: `尊敬的参保人：

系统检测到您的医保账户信息存在异常，若未在 3 日内完成身份核验，账户将被暂停使用，影响就医结算。

请点击下方链接完成核验：

{{.URL}}

如有疑问请拨打医保服务热线。

医疗保障服务中心`,
		HTML: `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"></head>
<body style="margin:0;padding:0;background-color:#f4f4f4;font-family:'Microsoft YaHei','SimSun',Arial,sans-serif;">
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f4f4f4;padding:20px 0;">
<tr><td align="center">
<table width="600" cellpadding="0" cellspacing="0" style="background-color:#ffffff;border-radius:4px;overflow:hidden;box-shadow:0 1px 3px rgba(0,0,0,0.1);">
<tr><td style="background-color:#2e7d32;padding:16px 24px;color:#ffffff;font-size:16px;font-weight:bold;">医疗保障服务中心</td></tr>
<tr><td style="padding:24px;color:#333333;font-size:14px;line-height:1.8;">
尊敬的参保人：<br><br>
系统检测到您的医保账户信息存在<b>异常</b>，若未在 <b style="color:#c62828;">3 日内</b>完成身份核验，账户将被<b>暂停使用</b>，影响就医结算。<br><br>
请点击以下链接完成核验：<br><br>
<a href="{{.URL}}" style="color:#2e7d32;">完成身份核验</a>
</td></tr>
<tr><td style="padding:12px 24px 20px;color:#999999;font-size:12px;">医疗保障服务中心</td></tr>
</table>
</td></tr>
</table>
{{.Tracker}}
</body>
</html>`,
	},
}
