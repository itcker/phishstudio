package models

var presetTrainingPages = []PresetTrainingPage{
	// ========== 钓鱼识别 ==========
	{
		Id:          "train-phishing-basic",
		Name:        "钓鱼邮件识别入门",
		Category:    "钓鱼识别",
		Description: "图文讲解钓鱼邮件的五大特征与三步核查法，附带 3 道基础测验题",
		Difficulty:  "初级",
		HTML: `<!DOCTYPE html>
<html lang="zh-CN">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>钓鱼邮件识别入门</title></head>
<body style="margin:0;padding:0;background:#f5f7fa;font-family:'Microsoft YaHei','PingFang SC',Arial,sans-serif;color:#1f2937;">
<div style="max-width:760px;margin:0 auto;padding:32px 20px;">
<div style="background:#ffffff;border-radius:12px;overflow:hidden;box-shadow:0 4px 20px rgba(0,0,0,0.06);">
<div style="background:linear-gradient(135deg,#0f2b46,#175178);padding:34px 38px;color:#ffffff;">
<div style="font-size:12px;opacity:0.7;letter-spacing:2px;margin-bottom:8px;">安全意识培训 · 第 01 课</div>
<h1 style="margin:0 0 8px;font-size:24px;">钓鱼邮件识别入门</h1>
<p style="margin:0;font-size:14px;opacity:0.8;">学习识别钓鱼邮件的核心特征，保护自己和企业的信息安全</p>
</div>
<div style="padding:30px 38px;">
<h2 style="font-size:17px;margin:0 0 14px;color:#0f2b46;">&#128273; 什么是钓鱼邮件？</h2>
<p style="font-size:14px;line-height:1.9;color:#4b5563;margin:0 0 24px;">
钓鱼邮件是攻击者伪装成可信机构或同事发送的欺诈邮件，目的是<b>窃取您的账号密码、财务信息，或在您的设备上植入恶意程序</b>。据统计，超过 90% 的网络攻击始于一封钓鱼邮件。
</p>
<h2 style="font-size:17px;margin:0 0 14px;color:#0f2b46;">&#9888; 钓鱼邮件的五大特征</h2>
<div style="display:flex;flex-direction:column;gap:10px;margin-bottom:24px;">
<div style="display:flex;align-items:flex-start;background:#fff8f6;border:1px solid #ffd6c4;border-radius:8px;padding:12px 16px;">
<span style="font-size:18px;margin-right:12px;">&#9312;</span>
<div style="font-size:14px;line-height:1.7;"><b>发件人地址可疑</b> —— 域名与官方不符，如 service@paypa1.com（数字 1 冒充字母 l）</div>
</div>
<div style="display:flex;align-items:flex-start;background:#fff8f6;border:1px solid #ffd6c4;border-radius:8px;padding:12px 16px;">
<span style="font-size:18px;margin-right:12px;">&#9313;</span>
<div style="font-size:14px;line-height:1.7;"><b>制造紧迫感</b> —— "账号将在 24 小时后停用""立即验证否则锁定"逼您仓促行动</div>
</div>
<div style="display:flex;align-items:flex-start;background:#fff8f6;border:1px solid #ffd6c4;border-radius:8px;padding:12px 16px;">
<span style="font-size:18px;margin-right:12px;">&#9314;</span>
<div style="font-size:14px;line-height:1.7;"><b>索要敏感信息</b> —— 正规机构绝不会通过邮件索要密码、验证码或银行卡号</div>
</div>
<div style="display:flex;align-items:flex-start;background:#fff8f6;border:1px solid #ffd6c4;border-radius:8px;padding:12px 16px;">
<span style="font-size:18px;margin-right:12px;">&#9315;</span>
<div style="font-size:14px;line-height:1.7;"><b>链接与显示文字不符</b> —— 悬停鼠标查看真实地址，往往指向陌生域名</div>
</div>
<div style="display:flex;align-items:flex-start;background:#fff8f6;border:1px solid #ffd6c4;border-radius:8px;padding:12px 16px;">
<span style="font-size:18px;margin-right:12px;">&#9316;</span>
<div style="font-size:14px;line-height:1.7;"><b>诱导下载附件</b> —— 伪装成发票、通知的 .exe、宏文档、压缩包可能含恶意程序</div>
</div>
</div>
<h2 style="font-size:17px;margin:0 0 14px;color:#0f2b46;">&#9989; 三步核查法</h2>
<div style="display:flex;gap:12px;margin-bottom:8px;flex-wrap:wrap;">
<div style="flex:1;min-width:180px;background:#f0f7ff;border-radius:8px;padding:16px;text-align:center;">
<div style="font-size:26px;margin-bottom:6px;">&#128269;</div>
<div style="font-size:14px;font-weight:600;">一查发件人</div>
<div style="font-size:12px;color:#6b7280;margin-top:4px;">核对完整邮箱域名</div>
</div>
<div style="flex:1;min-width:180px;background:#f0f7ff;border-radius:8px;padding:16px;text-align:center;">
<div style="font-size:26px;margin-bottom:6px;">&#128070;</div>
<div style="font-size:14px;font-weight:600;">二悬停链接</div>
<div style="font-size:12px;color:#6b7280;margin-top:4px;">查看真实跳转地址</div>
</div>
<div style="flex:1;min-width:180px;background:#f0f7ff;border-radius:8px;padding:16px;text-align:center;">
<div style="font-size:26px;margin-bottom:6px;">&#129309;</div>
<div style="font-size:14px;font-weight:600;">三渠道确认</div>
<div style="font-size:12px;color:#6b7280;margin-top:4px;">电话或当面核实再行动</div>
</div>
</div>
<div style="margin-top:24px;padding:16px;background:#ecfdf5;border:1px solid #a7f3d0;border-radius:8px;font-size:13px;line-height:1.8;color:#065f46;">
<b>&#128221; 记住：</b>拿不准就举报！发现可疑邮件请立即通过邮件客户端的"举报钓鱼"按钮上报，或联系 IT 安全团队。举报可疑邮件永远不会被责怪。
</div>
</div>
</div>
<p style="text-align:center;font-size:11px;color:#9ca3af;margin-top:16px;">企业安全意识培训 · 内部资料请勿外传</p>
</div>
</body>
</html>`,
		QuizJSON: `[{"question":"以下哪项是钓鱼邮件最常见的特征？","options":["发件人域名与官方不符","邮件带有公司 Logo","邮件是纯文本格式","邮件发送时间在工作时间"],"answer":0},{"question":"收到“账号将在24小时后停用，请立即验证”的邮件，正确的做法是？","options":["立即点击邮件中的链接验证","将信将疑地先输入一个假密码试试","不点击链接，通过官方渠道或电话核实","转发给同事让他们也验证"],"answer":2},{"question":"如何查看邮件中链接的真实地址？","options":["直接点击打开看内容","鼠标悬停在链接上查看提示的真实 URL","把邮件转发给 IT 就不用看了","无法查看，链接地址是隐藏的"],"answer":1}]`,
	},
	// ========== 密码安全 ==========
	{
		Id:          "train-password-guide",
		Name:        "密码安全指南",
		Category:    "密码安全",
		Description: "强密码四要素、密码分级管理与密码管理器推荐，附带 3 道测验题",
		Difficulty:  "初级",
		HTML: `<!DOCTYPE html>
<html lang="zh-CN">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>密码安全指南</title></head>
<body style="margin:0;padding:0;background:#f5f7fa;font-family:'Microsoft YaHei','PingFang SC',Arial,sans-serif;color:#1f2937;">
<div style="max-width:760px;margin:0 auto;padding:32px 20px;">
<div style="background:#ffffff;border-radius:12px;overflow:hidden;box-shadow:0 4px 20px rgba(0,0,0,0.06);">
<div style="background:linear-gradient(135deg,#3b1d5e,#6d28d9);padding:34px 38px;color:#ffffff;">
<div style="font-size:12px;opacity:0.7;letter-spacing:2px;margin-bottom:8px;">安全意识培训 · 第 02 课</div>
<h1 style="margin:0 0 8px;font-size:24px;">密码安全指南</h1>
<p style="margin:0;font-size:14px;opacity:0.8;">您的密码是企业数据的第一道防线</p>
</div>
<div style="padding:30px 38px;">
<h2 style="font-size:17px;margin:0 0 14px;color:#3b1d5e;">&#128272; 强密码四要素</h2>
<div style="display:grid;grid-template-columns:1fr 1fr;gap:10px;margin-bottom:24px;">
<div style="background:#f5f0ff;border:1px solid #ddd0f7;border-radius:8px;padding:14px 16px;font-size:14px;line-height:1.7;"><b style="color:#6d28d9;">① 够长</b><br>至少 12 位，长度是密码强度的第一要素</div>
<div style="background:#f5f0ff;border:1px solid #ddd0f7;border-radius:8px;padding:14px 16px;font-size:14px;line-height:1.7;"><b style="color:#6d28d9;">② 够杂</b><br>混合大小写字母、数字与符号</div>
<div style="background:#f5f0ff;border:1px solid #ddd0f7;border-radius:8px;padding:14px 16px;font-size:14px;line-height:1.7;"><b style="color:#6d28d9;">③ 无规律</b><br>不含生日、姓名、手机号、键盘序列</div>
<div style="background:#f5f0ff;border:1px solid #ddd0f7;border-radius:8px;padding:14px 16px;font-size:14px;line-height:1.7;"><b style="color:#6d28d9;">④ 不复用</b><br>一个站点泄露，处处复用等于全线失守</div>
</div>
<h2 style="font-size:17px;margin:0 0 14px;color:#3b1d5e;">&#128202; 密码分级管理</h2>
<table style="width:100%;border-collapse:collapse;font-size:13px;margin-bottom:24px;">
<tr style="background:#f9fafb;">
<th style="border:1px solid #e5e7eb;padding:10px 12px;text-align:left;">级别</th>
<th style="border:1px solid #e5e7eb;padding:10px 12px;text-align:left;">适用范围</th>
<th style="border:1px solid #e5e7eb;padding:10px 12px;text-align:left;">管理要求</th>
</tr>
<tr>
<td style="border:1px solid #e5e7eb;padding:10px 12px;"><b style="color:#dc2626;">核心级</b></td>
<td style="border:1px solid #e5e7eb;padding:10px 12px;">企业 SSO、邮箱、VPN、办公电脑开机密码</td>
<td style="border:1px solid #e5e7eb;padding:10px 12px;">独立设置 + 定期更换 + 开启双因素</td>
</tr>
<tr>
<td style="border:1px solid #e5e7eb;padding:10px 12px;"><b style="color:#d97706;">重要级</b></td>
<td style="border:1px solid #e5e7eb;padding:10px 12px;">网银、支付、云存储等个人重要账号</td>
<td style="border:1px solid #e5e7eb;padding:10px 12px;">独立设置 + 开启双因素</td>
</tr>
<tr>
<td style="border:1px solid #e5e7eb;padding:10px 12px;"><b style="color:#6b7280;">一般级</b></td>
<td style="border:1px solid #e5e7eb;padding:10px 12px;">论坛、资讯等低风险站点</td>
<td style="border:1px solid #e5e7eb;padding:10px 12px;">可交由密码管理器生成保存</td>
</tr>
</table>
<h2 style="font-size:17px;margin:0 0 14px;color:#3b1d5e;">&#128737; 推荐做法</h2>
<ul style="font-size:14px;line-height:2;color:#4b5563;margin:0 0 24px;padding-left:22px;">
<li><b>使用密码管理器</b>（企业推荐 Bitwarden / KeePass），只需记住一个主密码</li>
<li><b>开启双因素认证（2FA）</b>：密码泄露后仍能挡住攻击者</li>
<li><b> passphrase 起名法</b>：随机四五个词组合，如"紫色-海豚-唱片-楼梯-7"，好记又难破解</li>
<li><b>怀疑泄露立即改密</b>，并检查其他站点是否用了相同密码</li>
</ul>
<div style="margin-top:8px;padding:16px;background:#fef2f2;border:1px solid #fecaca;border-radius:8px;font-size:13px;line-height:1.8;color:#991b1b;">
<b>&#10060; 严禁：</b>把密码写在便签贴在显示器上；用微信/短信明文发送密码；在陌生网站输入企业账号密码。
</div>
</div>
</div>
<p style="text-align:center;font-size:11px;color:#9ca3af;margin-top:16px;">企业安全意识培训 · 内部资料请勿外传</p>
</div>
</body>
</html>`,
		QuizJSON: `[{"question":"以下哪个密码最安全？","options":["zhangsan1990","Password123!","紫色海豚唱片楼梯7","abc123456789"],"answer":2},{"question":"同一个密码在多个网站复用的最大风险是？","options":["容易忘记","一个网站泄露会导致所有网站账号失守","输入起来比较麻烦","没有什么风险"],"answer":1},{"question":"除了强密码之外，还能显著提升账号安全的措施是？","options":["经常更换用户名","开启双因素认证（2FA）","把密码告诉同事备份","用浏览器记住密码就不用管了"],"answer":1}]`,
	},
	// ========== 社交工程 ==========
	{
		Id:          "train-social-eng",
		Name:        "社交工程防范",
		Category:    "社交工程",
		Description: "剖析电话冒充、领导指令、现场尾随等非邮件类社工手法，附带 3 道情景测验题",
		Difficulty:  "中级",
		HTML: `<!DOCTYPE html>
<html lang="zh-CN">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>社交工程防范</title></head>
<body style="margin:0;padding:0;background:#f5f7fa;font-family:'Microsoft YaHei','PingFang SC',Arial,sans-serif;color:#1f2937;">
<div style="max-width:760px;margin:0 auto;padding:32px 20px;">
<div style="background:#ffffff;border-radius:12px;overflow:hidden;box-shadow:0 4px 20px rgba(0,0,0,0.06);">
<div style="background:linear-gradient(135deg,#7c2d12,#c2410c);padding:34px 38px;color:#ffffff;">
<div style="font-size:12px;opacity:0.7;letter-spacing:2px;margin-bottom:8px;">安全意识培训 · 第 03 课</div>
<h1 style="margin:0 0 8px;font-size:24px;">社交工程防范</h1>
<p style="margin:0;font-size:14px;opacity:0.8;">攻击最薄弱的环节从来不是系统，而是人</p>
</div>
<div style="padding:30px 38px;">
<h2 style="font-size:17px;margin:0 0 14px;color:#7c2d12;">&#127917; 什么是社交工程？</h2>
<p style="font-size:14px;line-height:1.9;color:#4b5563;margin:0 0 24px;">
社交工程（Social Engineering）是利用<b>人的信任、恐惧、好奇与服从权威等心理</b>来获取信息或权限的攻击手段。它可能是一通电话、一条微信、一个"领导"的指令，甚至是一次面对面的接触。钓鱼邮件只是其中最常见的一种形式。
</p>
<h2 style="font-size:17px;margin:0 0 14px;color:#7c2d12;">&#128250; 四类典型场景</h2>
<div style="display:flex;flex-direction:column;gap:14px;margin-bottom:24px;">
<div style="border-left:4px solid #c2410c;background:#fff7ed;border-radius:0 8px 8px 0;padding:14px 18px;">
<div style="font-size:15px;font-weight:600;margin-bottom:6px;">&#128222; 场景一：冒充 IT 支持</div>
<div style="font-size:13px;line-height:1.8;color:#57534e;">"我是 IT 部的，系统检测到您电脑有病毒，需要您现在配合远程操作，请告诉我验证码……"<br><b style="color:#c2410c;">应对：</b>挂断电话，拨打 IT 部门公开的官方内线核实。真 IT 不会索要验证码/密码。</div>
</div>
<div style="border-left:4px solid #c2410c;background:#fff7ed;border-radius:0 8px 8px 0;padding:14px 18px;">
<div style="font-size:15px;font-weight:600;margin-bottom:6px;">&#128099; 场景二：冒充领导的紧急指令</div>
<div style="font-size:13px;line-height:1.8;color:#57534e;">微信新好友头像和名字都是"总经理"："我在开会不方便通话，先给这个供应商转一笔保证金，回头补流程。"<br><b style="color:#c2410c;">应对：</b>财务类指令必须电话或当面与本人核实。头像昵称可以伪造，声音和流程不能。</div>
</div>
<div style="border-left:4px solid #c2410c;background:#fff7ed;border-radius:0 8px 8px 0;padding:14px 18px;">
<div style="font-size:15px;font-weight:600;margin-bottom:6px;">&#128100; 场景三：尾随进门（Tailgating）</div>
<div style="font-size:13px;line-height:1.8;color:#57534e;">陌生人双手抱着快递跟在您身后："不好意思我刷不了卡，帮我开下门呗，我赶时间。"<br><b style="color:#c2410c;">应对：</b>礼貌请对方自行刷卡或联系被访人。门禁的意义就在于"一人一卡"。</div>
</div>
<div style="border-left:4px solid #c2410c;background:#fff7ed;border-radius:0 8px 8px 0;padding:14px 18px;">
<div style="font-size:15px;font-weight:600;margin-bottom:6px;">&#128194; 场景四：投放恶意 U 盘</div>
<div style="font-size:13px;line-height:1.8;color:#57534e;">停车场捡到的 U 盘、会议散场后"神秘"出现的存储设备，插上想看看是谁丢的。<br><b style="color:#c2410c;">应对：</b>任何来路不明的存储介质都不要接入办公电脑，应上交安全团队处理。</div>
</div>
</div>
<h2 style="font-size:17px;margin:0 0 14px;color:#7c2d12;">&#128737; 三条铁律</h2>
<div style="display:flex;gap:10px;flex-wrap:wrap;">
<div style="flex:1;min-width:180px;background:#ffedd5;border-radius:8px;padding:16px;text-align:center;font-size:14px;font-weight:600;">不轻信<br><span style="font-weight:400;font-size:12px;color:#57534e;">身份需要核实，不止看头像昵称</span></div>
<div style="flex:1;min-width:180px;background:#ffedd5;border-radius:8px;padding:16px;text-align:center;font-size:14px;font-weight:600;">不透露<br><span style="font-weight:400;font-size:12px;color:#57534e;">密码验证码，谁要都不给</span></div>
<div style="flex:1;min-width:180px;background:#ffedd5;border-radius:8px;padding:16px;text-align:center;font-size:14px;font-weight:600;">多核实<br><span style="font-weight:400;font-size:12px;color:#57534e;">换一个渠道联系本人确认</span></div>
</div>
</div>
</div>
<p style="text-align:center;font-size:11px;color:#9ca3af;margin-top:16px;">企业安全意识培训 · 内部资料请勿外传</p>
</div>
</body>
</html>`,
		QuizJSON: `[{"question":"“总经理”通过微信要求紧急转账，称正在开会不方便通话，正确做法是？","options":["领导要求就先转，事后补流程","换个渠道（电话/当面）与本人核实后再处理","先转一半试试","让同事帮忙判断要不要转"],"answer":1},{"question":"有陌生人抱着快递跟在您身后请求帮开门禁，正确做法是？","options":["帮一下举手之劳","看他着急就帮忙开门","请对方自行刷卡或联系被访人接引","先开门再跟上去盘问"],"answer":2},{"question":"在停车场捡到一个 U 盘，正确的处理方式是？","options":["插到办公电脑上查看失主信息","插到家里电脑上看看","不接入任何电脑，上交安全团队","格式化后自己留用"],"answer":2}]`,
	},
	// ========== 综合测评 ==========
	{
		Id:          "train-comprehensive",
		Name:        "安全意识综合测评",
		Category:    "综合测评",
		Description: "汇总邮件、密码、社工、数据保护四个主题的复习要点页，配套 5 道综合测验题",
		Difficulty:  "高级",
		HTML: `<!DOCTYPE html>
<html lang="zh-CN">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>安全意识综合测评</title></head>
<body style="margin:0;padding:0;background:#f5f7fa;font-family:'Microsoft YaHei','PingFang SC',Arial,sans-serif;color:#1f2937;">
<div style="max-width:760px;margin:0 auto;padding:32px 20px;">
<div style="background:#ffffff;border-radius:12px;overflow:hidden;box-shadow:0 4px 20px rgba(0,0,0,0.06);">
<div style="background:linear-gradient(135deg,#064e3b,#0d9488);padding:34px 38px;color:#ffffff;">
<div style="font-size:12px;opacity:0.7;letter-spacing:2px;margin-bottom:8px;">安全意识培训 · 综合复习</div>
<h1 style="margin:0 0 8px;font-size:24px;">安全意识综合测评</h1>
<p style="margin:0;font-size:14px;opacity:0.8;">四大主题核心要点回顾，随后进入综合测验</p>
</div>
<div style="padding:30px 38px;">
<h2 style="font-size:17px;margin:0 0 14px;color:#064e3b;">&#128203; 核心要点速览</h2>
<div style="display:grid;grid-template-columns:1fr 1fr;gap:12px;margin-bottom:24px;">
<div style="background:#f0fdfa;border:1px solid #99f6e4;border-radius:8px;padding:16px;">
<div style="font-size:15px;font-weight:600;margin-bottom:8px;">&#9993; 邮件安全</div>
<ul style="margin:0;padding-left:18px;font-size:13px;line-height:1.9;color:#4b5563;">
<li>查发件人域名，不点可疑链接</li>
<li>悬停看真实 URL 再决定</li>
<li>可疑邮件立即举报</li>
</ul>
</div>
<div style="background:#f0fdfa;border:1px solid #99f6e4;border-radius:8px;padding:16px;">
<div style="font-size:15px;font-weight:600;margin-bottom:8px;">&#128272; 密码安全</div>
<ul style="margin:0;padding-left:18px;font-size:13px;line-height:1.9;color:#4b5563;">
<li>12 位以上，不复用不共享</li>
<li>重要账号全部开启 2FA</li>
<li>使用密码管理器</li>
</ul>
</div>
<div style="background:#f0fdfa;border:1px solid #99f6e4;border-radius:8px;padding:16px;">
<div style="font-size:15px;font-weight:600;margin-bottom:8px;">&#127917; 社交工程</div>
<ul style="margin:0;padding-left:18px;font-size:13px;line-height:1.9;color:#4b5563;">
<li>身份多渠道核实</li>
<li>验证码密码绝不外泄</li>
<li>陌生人尾随不帮开门</li>
</ul>
</div>
<div style="background:#f0fdfa;border:1px solid #99f6e4;border-radius:8px;padding:16px;">
<div style="font-size:15px;font-weight:600;margin-bottom:8px;">&#128194; 数据保护</div>
<ul style="margin:0;padding-left:18px;font-size:13px;line-height:1.9;color:#4b5563;">
<li>文件加密后再外发</li>
<li>涉密信息不上个人网盘</li>
<li>废弃设备交 IT 消磁处理</li>
</ul>
</div>
</div>
<h2 style="font-size:17px;margin:0 0 14px;color:#064e3b;">&#127919; 一图记住应急流程</h2>
<div style="display:flex;align-items:center;gap:6px;flex-wrap:wrap;margin-bottom:8px;">
<div style="background:#fef3c7;border:1px solid #fcd34d;border-radius:8px;padding:12px 14px;font-size:13px;font-weight:600;text-align:center;flex:1;min-width:110px;">发现异常<br><span style="font-weight:400;font-size:11px;color:#92400e;">点错链接/泄露信息</span></div>
<div style="font-size:16px;color:#0d9488;">&#10132;</div>
<div style="background:#ffedd5;border:1px solid #fdba74;border-radius:8px;padding:12px 14px;font-size:13px;font-weight:600;text-align:center;flex:1;min-width:110px;">立即断网<br><span style="font-weight:400;font-size:11px;color:#9a3412;">拔网线/断 WiFi</span></div>
<div style="font-size:16px;color:#0d9488;">&#10132;</div>
<div style="background:#fee2e2;border:1px solid #fca5a5;border-radius:8px;padding:12px 14px;font-size:13px;font-weight:600;text-align:center;flex:1;min-width:110px;">改密码<br><span style="font-weight:400;font-size:11px;color:#991b1b;">优先改核心账号</span></div>
<div style="font-size:16px;color:#0d9488;">&#10132;</div>
<div style="background:#dcfce7;border:1px solid #86efac;border-radius:8px;padding:12px 14px;font-size:13px;font-weight:600;text-align:center;flex:1;min-width:110px;">上报<br><span style="font-weight:400;font-size:11px;color:#166534;">联系安全团队</span></div>
</div>
<div style="margin-top:22px;padding:16px;background:#ecfdf5;border:1px solid #a7f3d0;border-radius:8px;font-size:13px;line-height:1.8;color:#065f46;">
<b>&#127807; 安全文化：</b>犯错不可怕，隐瞒才危险。第一时间上报的员工是企业的资产而不是责任方。早报告一分钟，损失少一大截。
</div>
</div>
</div>
<p style="text-align:center;font-size:11px;color:#9ca3af;margin-top:16px;">企业安全意识培训 · 内部资料请勿外传</p>
</div>
</body>
</html>`,
		QuizJSON: `[{"question":"同事发来邮件附了一个“年会名单.exe”，正确的处理方式是？","options":["是同事发来的，直接打开","先下载再用杀毒软件扫描后打开","不打开，联系本人确认（邮箱可能被盗用）","转发给其他同事帮忙看看"],"answer":2},{"question":"下列哪种行为最可能导致企业数据泄露？","options":["使用公司统一密码管理器","将客户名单上传到个人网盘分享","给文档设置打开密码","定期更换密码"],"answer":1},{"question":"误点了钓鱼邮件中的链接并输入了密码，第一时间应该？","options":["删除邮件当作没发生","立即修改密码并上报安全团队","等观察几天看看有没有异常","只在朋友圈提醒朋友小心"],"answer":1},{"question":"关于双因素认证（2FA），以下说法正确的是？","options":["有了强密码就不需要 2FA","2FA 会让所有操作变慢，不建议开启","即使密码泄露，2FA 也能阻止大部分账号被盗","2FA 就是指设置两个密码"],"answer":2},{"question":"处置不再使用的旧办公电脑，正确做法是？","options":["直接卖二手","自己格式化后送人","交给 IT 部门做数据清除/消磁处理","把文件拖进回收站即可"],"answer":2}]`,
	},
	{
		Id:          "tp-seasonal-scams",
		Name:        "季节性话术识别",
		Category:    "通用安全",
		Description: "拆解退税、医保停用等季节性高发话术的共性套路：时间压迫 + 利益/损失诱导 + 高仿官方域名",
		HTML: `<!DOCTYPE html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1.0"><title>季节性话术识别</title><style>body{font-family:"Microsoft YaHei",sans-serif;max-width:720px;margin:0 auto;padding:24px;color:#333;line-height:1.9}h1{color:#1e5e94;font-size:22px;border-bottom:2px solid #1e5e94;padding-bottom:8px}.tip{background:#f0f7f9;border-left:4px solid #1e5e94;padding:12px 16px;border-radius:4px;margin:14px 0}.warn{color:#c62828;font-weight:700}li{margin:6px 0}</style></head><body>
<h1>这封"官方通知"是怎么骗人的？</h1>
<p>您刚才收到的是一次<b>安全演练</b>。这类"退税到账""医保停用"邮件每年都在特定季节集中爆发，我们拆解它的三个共性套路：</p>
<div class="tip"><b>套路一：掐着日历行骗。</b>3-6 月谈退税、年底谈医保缴费——攻击者比谁都清楚什么季节您会对什么话题放松警惕。</div>
<div class="tip"><b>套路二：时间压迫 + 损失恐吓。</b>"3 日内不核验将停用""逾期视为放弃"——制造紧迫感让您来不及核实。<span class="warn">真实的政务通知从不要求您点邮件链接办理敏感业务。</span></div>
<div class="tip"><b>套路三：高仿官方视觉。</b>蓝色税务头、绿色医保头、红头文件样式都能伪造。辨别唯一可靠的是<b>域名</b>：官方业务请认准 gov.cn 结尾，或直接打开官方 App 办理。</div>
<h2>三条铁律</h2>
<ul><li>涉及<b>钱和账户</b>的通知，一律通过官方 App 或致电官方热线核实，不点邮件内链接；</li>
<li>看清发件域名：&#9670;refund-tax.cn 这类仿冒域名与官方毫无关系；</li>
<li>拿不准时转发给安全团队甄别——报对了不丢人，中招了才麻烦。</li></ul>
<p style="color:#888;font-size:13px;">本页面由企业安全意识演练平台生成，您的学习记录已保存。</p></body></html>`,
		QuizJSON: `[{"question":""6 月 30 日前不确认退税视为放弃"这类话术的核心目的是？","options":["提醒您按时办理","制造紧迫感让您来不及核实","官方流程要求","测试您的账户状态"],"answer":1},{"question":"收到“医保账户将停用”的邮件，最稳妥的做法是？","options":["立即点击链接核验","转发家人帮忙判断","通过官方 App 或致电官方热线核实","回复邮件询问"],"answer":2},{"question":"判断政务类邮件真伪最可靠的依据是？","options":["邮件头图是否精美","语气是否官方","发件域名是否为官方域名（如 gov.cn）","是否有红头文件样式"],"answer":2}]`,
	},
}
