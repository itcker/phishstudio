package models

var presetPages = []PresetPage{
	// ========== 企业邮箱 ==========
	{
		Id:             "page-mail-classic",
		Name:           "企业邮箱登录页（经典版）",
		Category:       "企业邮箱",
		Description:    "仿企业邮箱 WebMail 登录页，居中卡片布局，适合面向全员的基础钓鱼演练",
		Difficulty:     "初级",
		LinkedTraining: "train-phishing-basic",
		HTML: `<!DOCTYPE html>
<html lang="zh-CN">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>企业邮箱</title></head>
<body style="margin:0;padding:0;height:100vh;display:flex;align-items:center;justify-content:center;background:linear-gradient(135deg,#1a73e8 0%,#0d47a1 100%);font-family:'Microsoft YaHei','PingFang SC',Arial,sans-serif;">
<div style="width:380px;background:#ffffff;border-radius:8px;box-shadow:0 10px 40px rgba(0,0,0,0.25);overflow:hidden;">
<div style="background:#ffffff;padding:34px 36px 10px;text-align:center;">
<div style="width:56px;height:56px;margin:0 auto 14px;border-radius:12px;background:linear-gradient(135deg,#1a73e8,#0d47a1);line-height:56px;font-size:28px;color:#fff;">&#9993;</div>
<h1 style="margin:0 0 4px;font-size:20px;color:#202124;">企业邮箱</h1>
<p style="margin:0 0 20px;font-size:12px;color:#9aa0a6;">安全 · 稳定 · 高效的办公通信平台</p>
</div>
<form method="POST" style="padding:0 36px 30px;margin:0;">
<input type="text" name="username" placeholder="邮箱账号 / 用户名" required
style="width:100%;box-sizing:border-box;height:44px;margin-bottom:14px;padding:0 14px;border:1px solid #dadce0;border-radius:6px;font-size:14px;outline:none;" >
<input type="password" name="password" placeholder="密码" required
style="width:100%;box-sizing:border-box;height:44px;margin-bottom:8px;padding:0 14px;border:1px solid #dadce0;border-radius:6px;font-size:14px;outline:none;" >
<div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:18px;font-size:12px;color:#5f6368;">
<label style="margin:0;cursor:pointer;"><input type="checkbox" style="vertical-align:-2px;margin-right:4px;">记住登录状态</label>
<a href="#" style="color:#1a73e8;text-decoration:none;">忘记密码？</a>
</div>
<button type="submit" style="width:100%;height:44px;border:0;border-radius:6px;background:#1a73e8;color:#ffffff;font-size:16px;cursor:pointer;">登 录</button>
<p style="margin:16px 0 0;text-align:center;font-size:11px;color:#b0b5bc;">建议使用 Chrome / Edge 浏览器 · 登录即代表同意服务条款</p>
</form>
</div>
</body>
</html>`,
	},
	{
		Id:             "page-mail-expiry",
		Name:           "企业邮箱账号过期验证",
		Category:       "企业邮箱",
		Description:    "邮箱登录页 + 顶部账号过期警示条，制造紧迫感，适合检验员工面对压力场景的判断力",
		Difficulty:     "中级",
		LinkedTraining: "train-password-guide",
		HTML: `<!DOCTYPE html>
<html lang="zh-CN">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>账号安全验证</title></head>
<body style="margin:0;padding:0;height:100vh;display:flex;align-items:center;justify-content:center;background:#f0f2f5;font-family:'Microsoft YaHei','PingFang SC',Arial,sans-serif;">
<div style="width:400px;">
<div style="background:#fff8e6;border:1px solid #ffe0a3;border-radius:8px 8px 0 0;padding:12px 18px;font-size:13px;color:#8a6d3b;">
<b>&#9888; 系统提示：</b>您的邮箱账号将于 <b>24 小时</b>后停用，请立即验证身份并更新密码
</div>
<div style="background:#ffffff;border:1px solid #e5e7eb;border-top:0;border-radius:0 0 8px 8px;padding:30px 34px;box-shadow:0 6px 24px rgba(0,0,0,0.06);">
<div style="text-align:center;margin-bottom:22px;">
<div style="width:48px;height:48px;margin:0 auto 10px;border-radius:50%;background:#e8f0fe;line-height:48px;font-size:22px;color:#1a73e8;">&#9993;</div>
<h1 style="margin:0;font-size:18px;color:#202124;">身份验证中心</h1>
</div>
<form method="POST" style="margin:0;">
<input type="text" name="username" placeholder="请输入邮箱账号" required
style="width:100%;box-sizing:border-box;height:42px;margin-bottom:12px;padding:0 14px;border:1px solid #d9d9d9;border-radius:6px;font-size:14px;outline:none;">
<input type="password" name="password" placeholder="请输入当前密码" required
style="width:100%;box-sizing:border-box;height:42px;margin-bottom:18px;padding:0 14px;border:1px solid #d9d9d9;border-radius:6px;font-size:14px;outline:none;">
<button type="submit" style="width:100%;height:42px;border:0;border-radius:6px;background:#faad14;color:#fff;font-size:15px;font-weight:bold;cursor:pointer;">立即验证</button>
</form>
<p style="margin:16px 0 0;text-align:center;font-size:11px;color:#bfbfbf;">如非本人操作请忽略本页面 · IT服务台 8001</p>
</div>
</div>
</body>
</html>`,
	},
	// ========== 办公系统 ==========
	{
		Id:             "page-oa-portal",
		Name:           "OA 协同办公平台登录",
		Category:       "办公系统",
		Description:    "仿 OA 办公系统登录页，左侧品牌栏 + 右侧登录表单的分栏布局，仿真度高",
		Difficulty:     "中级",
		LinkedTraining: "train-phishing-basic",
		HTML: `<!DOCTYPE html>
<html lang="zh-CN">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>OA协同办公平台</title></head>
<body style="margin:0;padding:0;height:100vh;display:flex;font-family:'Microsoft YaHei','PingFang SC',Arial,sans-serif;background:#ffffff;">
<div style="flex:1;background:linear-gradient(160deg,#0f2b46 0%,#123a5c 60%,#175178 100%);display:flex;flex-direction:column;justify-content:center;padding:0 8%;color:#ffffff;">
<div style="width:52px;height:52px;border-radius:10px;background:rgba(255,255,255,0.12);line-height:52px;text-align:center;font-size:24px;margin-bottom:26px;">&#9635;</div>
<h2 style="margin:0 0 14px;font-size:26px;font-weight:600;">OA 协同办公平台</h2>
<p style="margin:0 0 34px;font-size:14px;color:rgba(255,255,255,0.65);line-height:1.8;">流程审批 · 公文管理 · 会议日程<br>移动办公 · 一站式企业协作</p>
<div style="font-size:12px;color:rgba(255,255,255,0.4);">&#9679; 系统运行正常 &nbsp;&nbsp; v6.2.1</div>
</div>
<div style="width:440px;display:flex;flex-direction:column;justify-content:center;padding:0 52px;background:#ffffff;">
<h1 style="margin:0 0 6px;font-size:22px;color:#1f2937;">欢迎登录</h1>
<p style="margin:0 0 30px;font-size:13px;color:#9ca3af;">请使用企业统一账号完成登录</p>
<form method="POST" style="margin:0;">
<label style="display:block;font-size:13px;color:#4b5563;margin-bottom:6px;">账号</label>
<input type="text" name="username" placeholder="工号 / 域账号" required
style="width:100%;box-sizing:border-box;height:42px;margin-bottom:16px;padding:0 14px;border:1px solid #d1d5db;border-radius:6px;font-size:14px;outline:none;">
<label style="display:block;font-size:13px;color:#4b5563;margin-bottom:6px;">密码</label>
<input type="password" name="password" placeholder="请输入密码" required
style="width:100%;box-sizing:border-box;height:42px;margin-bottom:22px;padding:0 14px;border:1px solid #d1d5db;border-radius:6px;font-size:14px;outline:none;">
<button type="submit" style="width:100%;height:42px;border:0;border-radius:6px;background:#0f2b46;color:#ffffff;font-size:15px;cursor:pointer;">登 录</button>
<div style="display:flex;justify-content:space-between;margin-top:18px;font-size:12px;">
<a href="#" style="color:#6b7280;text-decoration:none;">忘记密码</a>
<a href="#" style="color:#6b7280;text-decoration:none;">申请账号</a>
</div>
</form>
</div>
</body>
</html>`,
	},
	// ========== 文档共享 ==========
	{
		Id:             "page-doc-share",
		Name:           "机密文档在线预览",
		Category:       "文档共享",
		Description:    "仿文档分享平台：文件信息 + 登录解锁预览，利用好奇心诱导凭据输入，适合高仿真演练",
		Difficulty:     "高级",
		LinkedTraining: "train-phishing-basic",
		HTML: `<!DOCTYPE html>
<html lang="zh-CN">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>文档分享</title></head>
<body style="margin:0;padding:0;min-height:100vh;display:flex;align-items:center;justify-content:center;background:#eef1f6;font-family:'Microsoft YaHei','PingFang SC',Arial,sans-serif;">
<div style="width:430px;">
<div style="background:#ffffff;border-radius:10px 10px 0 0;border:1px solid #e2e8f0;border-bottom:0;padding:26px 30px;display:flex;align-items:center;">
<div style="width:52px;height:60px;margin-right:18px;background:#f5f7fa;border:1px solid #e2e8f0;border-radius:4px;position:relative;">
<div style="position:absolute;top:0;right:0;width:14px;height:14px;background:#3b82f6;"></div>
<div style="position:absolute;top:20px;left:0;right:0;text-align:center;font-size:10px;color:#64748b;">DOCX</div>
</div>
<div style="flex:1;">
<div style="font-size:15px;font-weight:600;color:#1e293b;">2026年度薪酬调整方案（终版）.docx</div>
<div style="font-size:12px;color:#94a3b8;margin-top:4px;">2.4 MB · 来自：人力资源部 · 有效期 24 小时</div>
</div>
</div>
<div style="background:#f8fafc;border:1px solid #e2e8f0;border-top:1px dashed #cbd5e1;padding:18px 30px;font-size:12px;color:#64748b;">
&#128274; 该文档已加密，请使用企业账号登录后在线预览
</div>
<div style="background:#ffffff;border:1px solid #e2e8f0;border-top:0;border-radius:0 0 10px 10px;padding:24px 30px 28px;">
<form method="POST" style="margin:0;">
<input type="text" name="username" placeholder="企业账号" required
style="width:100%;box-sizing:border-box;height:42px;margin-bottom:12px;padding:0 14px;border:1px solid #d1d5db;border-radius:6px;font-size:14px;outline:none;">
<input type="password" name="password" placeholder="密码" required
style="width:100%;box-sizing:border-box;height:42px;margin-bottom:16px;padding:0 14px;border:1px solid #d1d5db;border-radius:6px;font-size:14px;outline:none;">
<button type="submit" style="width:100%;height:42px;border:0;border-radius:6px;background:#2563eb;color:#ffffff;font-size:15px;cursor:pointer;">&#128275; 解锁并预览</button>
</form>
<p style="margin:14px 0 0;font-size:11px;color:#cbd5e1;text-align:center;">企业文档云 · 安全分享</p>
</div>
</div>
</body>
</html>`,
	},
	// ========== 身份认证 ==========
	{
		Id:             "page-sso-password",
		Name:           "统一身份认证密码修改",
		Category:       "密码重置",
		Description:    "仿统一身份认证（SSO）密码修改页，三段式输入框，配合密码过期类邮件使用效果最佳",
		Difficulty:     "中级",
		LinkedTraining: "train-password-guide",
		HTML: `<!DOCTYPE html>
<html lang="zh-CN">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>统一身份认证</title></head>
<body style="margin:0;padding:0;min-height:100vh;display:flex;align-items:center;justify-content:center;background:linear-gradient(180deg,#f8f9fb 0%,#eef1f6 100%);font-family:'Microsoft YaHei','PingFang SC',Arial,sans-serif;">
<div style="width:420px;">
<div style="text-align:center;margin-bottom:22px;">
<div style="width:52px;height:52px;margin:0 auto 12px;border-radius:50%;background:#e8f0fe;line-height:52px;font-size:24px;color:#1a73e8;">&#128272;</div>
<h1 style="margin:0;font-size:20px;color:#1f2937;">统一身份认证平台</h1>
<p style="margin:6px 0 0;font-size:13px;color:#6b7280;">为保障账号安全，请先验证身份后修改密码</p>
</div>
<div style="background:#ffffff;border:1px solid #e5e7eb;border-radius:10px;padding:28px 32px;box-shadow:0 6px 24px rgba(0,0,0,0.05);">
<form method="POST" style="margin:0;">
<label style="display:block;font-size:13px;color:#4b5563;margin-bottom:6px;">当前密码</label>
<input type="password" name="password" placeholder="请输入当前密码" required
style="width:100%;box-sizing:border-box;height:42px;margin-bottom:14px;padding:0 14px;border:1px solid #d1d5db;border-radius:6px;font-size:14px;outline:none;">
<label style="display:block;font-size:13px;color:#4b5563;margin-bottom:6px;">新密码</label>
<input type="password" name="new_password" placeholder="8 位以上，含大小写字母和数字" required
style="width:100%;box-sizing:border-box;height:42px;margin-bottom:14px;padding:0 14px;border:1px solid #d1d5db;border-radius:6px;font-size:14px;outline:none;">
<label style="display:block;font-size:13px;color:#4b5563;margin-bottom:6px;">确认新密码</label>
<input type="password" name="confirm_password" placeholder="再次输入新密码" required
style="width:100%;box-sizing:border-box;height:42px;margin-bottom:20px;padding:0 14px;border:1px solid #d1d5db;border-radius:6px;font-size:14px;outline:none;">
<input type="hidden" name="username" value="">
<button type="submit" style="width:100%;height:42px;border:0;border-radius:6px;background:#1a73e8;color:#ffffff;font-size:15px;cursor:pointer;">验证并修改密码</button>
</form>
<div style="margin-top:16px;padding-top:16px;border-top:1px solid #f3f4f6;font-size:12px;color:#9ca3af;text-align:center;">
遇到问题？联系 IT 服务台 · 内线 8001
</div>
</div>
</div>
</body>
</html>`,
	},
	// ========== 远程接入 ==========
	{
		Id:             "page-vpn-portal",
		Name:           "员工 VPN 远程接入认证",
		Category:       "远程接入",
		Description:    "仿深色系 VPN 登录页，搭配 VPN 账号升级类邮件，面向远程办公场景的演练",
		Difficulty:     "高级",
		LinkedTraining: "train-password-guide",
		HTML: `<!DOCTYPE html>
<html lang="zh-CN">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>SSL VPN 远程接入</title></head>
<body style="margin:0;padding:0;height:100vh;display:flex;align-items:center;justify-content:center;background:radial-gradient(ellipse at top,#16213e 0%,#0f1626 60%,#0a0f1a 100%);font-family:'Microsoft YaHei','PingFang SC',Arial,sans-serif;">
<div style="width:400px;background:rgba(255,255,255,0.04);border:1px solid rgba(255,255,255,0.08);border-radius:12px;padding:36px 38px;backdrop-filter:blur(6px);">
<div style="text-align:center;margin-bottom:28px;">
<div style="width:54px;height:54px;margin:0 auto 14px;border-radius:50%;background:rgba(59,130,246,0.15);border:1px solid rgba(59,130,246,0.3);line-height:54px;font-size:24px;">&#128274;</div>
<h1 style="margin:0 0 6px;font-size:19px;color:#e5e7eb;font-weight:600;">SSL VPN 远程接入系统</h1>
<p style="margin:0;font-size:12px;color:#6b7280;">Remote Access · 双因素认证已启用</p>
</div>
<form method="POST" style="margin:0;">
<label style="display:block;font-size:12px;color:#9ca3af;margin-bottom:6px;">域账号 / Domain Account</label>
<input type="text" name="username" placeholder="name@corp.local" required
style="width:100%;box-sizing:border-box;height:44px;margin-bottom:16px;padding:0 14px;background:rgba(255,255,255,0.05);border:1px solid rgba(255,255,255,0.12);border-radius:6px;color:#e5e7eb;font-size:14px;outline:none;">
<label style="display:block;font-size:12px;color:#9ca3af;margin-bottom:6px;">密码 / Password</label>
<input type="password" name="password" placeholder="请输入密码" required
style="width:100%;box-sizing:border-box;height:44px;margin-bottom:22px;padding:0 14px;background:rgba(255,255,255,0.05);border:1px solid rgba(255,255,255,0.12);border-radius:6px;color:#e5e7eb;font-size:14px;outline:none;">
<button type="submit" style="width:100%;height:44px;border:0;border-radius:6px;background:linear-gradient(90deg,#2563eb,#1d4ed8);color:#ffffff;font-size:15px;letter-spacing:4px;cursor:pointer;">登 录</button>
</form>
<div style="margin-top:22px;padding-top:18px;border-top:1px solid rgba(255,255,255,0.06);font-size:11px;color:#4b5563;text-align:center;line-height:1.8;">
仅限授权员工使用 · 接入行为将被审计记录<br>IT安全运营中心 &copy; 2026
</div>
</div>
</body>
</html>`,
	},
	// ========== 银行金融 ==========
	{
		Id:             "page-bank-portal",
		Name:           "企业财务门户登录页",
		Category:       "银行金融",
		Description:    "仿企业财务平台登录页，深蓝配色 + 账户核验提示条，配合“企业财务门户年审核验”邮件使用",
		Difficulty:     "中级",
		LinkedTraining: "train-phishing-basic",
		HTML: `<!DOCTYPE html>
<html lang="zh-CN">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>企业财务门户</title></head>
<body style="margin:0;padding:0;min-height:100vh;display:flex;align-items:center;justify-content:center;background:linear-gradient(180deg,#0d47a1 0%,#1565c0 55%,#e3f2fd 100%);font-family:'Microsoft YaHei','PingFang SC',Arial,sans-serif;">
<div style="width:860px;max-width:94%;background:#ffffff;border-radius:8px;overflow:hidden;box-shadow:0 10px 40px rgba(13,71,161,0.35);display:flex;">
<div style="flex:1.1;background:linear-gradient(160deg,#0d47a1,#002171);padding:40px 34px;color:#ffffff;">
<div style="font-size:22px;font-weight:700;letter-spacing:2px;">&#127974; 企业财务门户</div>
<div style="font-size:12px;color:rgba(255,255,255,0.75);margin-top:6px;">CORPORATE BANKING</div>
<div style="margin-top:34px;font-size:13px;line-height:2.0;color:rgba(255,255,255,0.92);">
&#128273; 账户年度核验通道已开启<br>
&#128200; 核验期间不影响账户查询<br>
&#128274; 全程加密传输，保障信息安全
</div>
<div style="margin-top:36px;padding:12px 14px;background:rgba(255,255,255,0.12);border-radius:6px;font-size:12px;line-height:1.8;color:rgba(255,255,255,0.95);">
&#9888;&#65039; 监管提示：银行不会以任何形式索要短信验证码，谨防诈骗。
</div>
</div>
<div style="flex:1;padding:40px 36px;">
<div style="font-size:18px;font-weight:600;color:#0d47a1;">账户核验登录</div>
<div style="font-size:12px;color:#90a4ae;margin-top:6px;">请使用企业财务门户操作员账号登录完成核验</div>
<div style="margin:16px 0;padding:10px 12px;background:#e3f2fd;border:1px solid #bbdefb;border-radius:4px;font-size:12px;color:#1565c0;">
&#9203; 检测到贵单位账户待核验，请于 <b>5 个工作日内</b> 完成
</div>
<form method="POST" style="margin:0;">
<input type="text" name="username" placeholder="操作员账号 / 客户号" required
style="width:100%;box-sizing:border-box;height:44px;margin-bottom:14px;padding:0 14px;border:1px solid #cfd8dc;border-radius:4px;font-size:14px;outline:none;">
<input type="password" name="password" placeholder="登录密码" required
style="width:100%;box-sizing:border-box;height:44px;margin-bottom:6px;padding:0 14px;border:1px solid #cfd8dc;border-radius:4px;font-size:14px;outline:none;">
<div style="font-size:11px;color:#b0bec5;margin-bottom:16px;">&#128274; 建议使用密码键盘输入</div>
<button type="submit" style="width:100%;height:44px;border:0;border-radius:4px;background:#0d47a1;color:#ffffff;font-size:15px;font-weight:600;cursor:pointer;">登 录</button>
</form>
<p style="margin:18px 0 0;font-size:11px;color:#cfd8dc;text-align:center;">遇到问题？请联系贵单位客户经理</p>
</div>
</div>
</body>
</html>`,
	},
	// ========== 税务发票 ==========
	{
		Id:             "page-invoice-check",
		Name:           "电子发票查验平台",
		Category:       "税务发票",
		Description:    "仿电子发票查验平台：发票信息卡 + 登录查验表单，配合“电子发票查验下载”邮件使用",
		Difficulty:     "初级",
		LinkedTraining: "train-phishing-basic",
		HTML: `<!DOCTYPE html>
<html lang="zh-CN">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>电子发票查验</title></head>
<body style="margin:0;padding:0;min-height:100vh;display:flex;align-items:center;justify-content:center;background:#e0f2f1;font-family:'Microsoft YaHei','PingFang SC',Arial,sans-serif;">
<div style="width:440px;max-width:94%;">
<div style="display:flex;align-items:center;justify-content:center;margin-bottom:16px;">
<span style="font-size:20px;font-weight:700;color:#00695c;">&#129534; 电子发票查验平台</span>
</div>
<div style="background:#ffffff;border-radius:10px;overflow:hidden;box-shadow:0 4px 20px rgba(0,105,92,0.15);">
<div style="padding:20px 28px;border-bottom:1px dashed #b2dfdb;">
<div style="font-size:15px;font-weight:600;color:#37474f;">增值税电子普通发票</div>
<table style="width:100%;margin-top:10px;font-size:12.5px;color:#78909c;line-height:2.0;">
<tr><td style="width:76px;">开票日期</td><td>2026年10月13日</td></tr>
<tr><td>发票金额</td><td><b style="color:#00695c;font-size:15px;">386.00 元</b></td></tr>
<tr><td>当前状态</td><td><span style="display:inline-block;padding:1px 10px;border-radius:10px;background:#e8f5e9;color:#2e7d32;font-size:11px;">已开具 · 待查验</span></td></tr>
</table>
</div>
<div style="padding:22px 28px 26px;">
<div style="font-size:13px;color:#546e7a;margin-bottom:14px;">查验发票需登录平台账号，登录后可在线查验真伪并下载 PDF 版本：</div>
<form method="POST" style="margin:0;">
<input type="text" name="username" placeholder="手机号 / 身份证号" required
style="width:100%;box-sizing:border-box;height:42px;margin-bottom:12px;padding:0 14px;border:1px solid #cfd8dc;border-radius:6px;font-size:14px;outline:none;">
<input type="password" name="password" placeholder="查询密码" required
style="width:100%;box-sizing:border-box;height:42px;margin-bottom:16px;padding:0 14px;border:1px solid #cfd8dc;border-radius:6px;font-size:14px;outline:none;">
<button type="submit" style="width:100%;height:42px;border:0;border-radius:6px;background:#00695c;color:#ffffff;font-size:15px;cursor:pointer;">登录并查验发票</button>
</form>
</div>
</div>
<p style="margin:14px 0 0;font-size:11px;color:#90a4ae;text-align:center;line-height:1.8;">查验有效期 30 天 · 电子发票与纸质发票具有同等法律效力</p>
</div>
</body>
</html>`,
	},
	// ========== IT 安全 ==========
	{
		Id:             "page-patch-portal",
		Name:           "终端补丁自服务门户",
		Category:       "IT通知",
		Description:    "仿终端补丁自服务门户，深色终端风格 + 断网倒计时警示，配合“紧急安全补丁安装”邮件使用",
		Difficulty:     "中级",
		LinkedTraining: "train-phishing-basic",
		HTML: `<!DOCTYPE html>
<html lang="zh-CN">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>终端补丁自服务门户</title></head>
<body style="margin:0;padding:0;min-height:100vh;display:flex;align-items:center;justify-content:center;background:radial-gradient(ellipse at top,#1e2733 0%,#141b24 60%,#0c1117 100%);font-family:'Microsoft YaHei','PingFang SC',Arial,sans-serif;">
<div style="width:470px;max-width:94%;">
<div style="background:#1a222e;border:1px solid #2c3a4d;border-radius:10px;overflow:hidden;box-shadow:0 12px 40px rgba(0,0,0,0.5);">
<div style="display:flex;align-items:center;padding:16px 24px;border-bottom:1px solid #2c3a4d;background:#161e29;">
<div style="width:10px;height:10px;border-radius:50%;background:#f23645;margin-right:7px;"></div>
<div style="width:10px;height:10px;border-radius:50%;background:#f5a623;margin-right:7px;"></div>
<div style="width:10px;height:10px;border-radius:50%;background:#2ecc71;"></div>
<div style="flex:1;text-align:center;font-size:13px;color:#8fa3ba;">终端补丁自服务门户 — Patch Self-Service</div>
</div>
<div style="padding:26px 30px 30px;">
<div style="display:flex;align-items:center;padding:10px 14px;background:rgba(242,54,69,0.12);border:1px solid rgba(242,54,69,0.35);border-radius:6px;margin-bottom:20px;">
<span style="font-size:14px;margin-right:10px;">&#128680;</span>
<span style="font-size:12.5px;color:#ff8a94;line-height:1.7;">高危漏洞 CVE-2026-31415 在野利用中 · 未安装终端将于 <b>22:00 断网隔离</b></span>
</div>
<div style="font-size:13px;color:#b0bec5;margin-bottom:6px;font-family:Consolas,monospace;">&gt; 请使用域账号登录以下载并安装补丁：</div>
<form method="POST" style="margin:0;">
<input type="text" name="username" placeholder="域账号（例：zhangsan）" required
style="width:100%;box-sizing:border-box;height:42px;margin-bottom:12px;padding:0 14px;background:#0f1620;border:1px solid #2c3a4d;border-radius:6px;color:#e6edf3;font-size:14px;outline:none;">
<input type="password" name="password" placeholder="域账号密码" required
style="width:100%;box-sizing:border-box;height:42px;margin-bottom:18px;padding:0 14px;background:#0f1620;border:1px solid #2c3a4d;border-radius:6px;color:#e6edf3;font-size:14px;outline:none;">
<button type="submit" style="width:100%;height:42px;border:0;border-radius:6px;background:linear-gradient(135deg,#2563eb,#1d4ed8);color:#ffffff;font-size:14px;font-weight:600;cursor:pointer;">&#128190; 认证并安装补丁</button>
</form>
<div style="margin-top:18px;padding-top:14px;border-top:1px dashed #2c3a4d;font-size:11px;color:#5d7290;line-height:1.9;">
安装过程约 5 分钟，期间请勿关机 · 完成后终端自动恢复网络<br>
银行、监管机构与 IT 部门均不会电话索要密码或验证码
</div>
</div>
</div>
<p style="margin:14px 0 0;font-size:11px;color:#4a5c74;text-align:center;">IT安全响应组 · 信息安全中心</p>
</div>
</body>
</html>`,
	},
}
