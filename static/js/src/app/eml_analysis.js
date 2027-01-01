// 邮件安全分析页：上传 .eml → 服务端解析 → 渲染风险报告
var emlFile = null

var EML_LEVELS = {
    "低危": "#52C41A",
    "中危": "#FFB300",
    "高危": "#FA541C",
    "严重": "#E53935"
}

function fmtSize(n) {
    if (!n && n !== 0) return "--"
    if (n >= 1048576) return (n / 1048576).toFixed(1) + " MB"
    if (n >= 1024) return Math.round(n / 1024) + " KB"
    return n + " B"
}

function selectEMLFile(f) {
    emlFile = f
    $("#fileName").text(f.name)
    $("#fileSize").text(fmtSize(f.size))
    $("#fileBar").show()
}

function analyzeEML() {
    if (!emlFile) return
    $("#report").hide()
    $("#analyzing").show()
    var fd = new FormData()
    fd.append("file", emlFile)
    $.ajax({
        url: "/api/eml/analyze",
        method: "POST",
        data: fd,
        processData: false,
        contentType: false,
        headers: { "Authorization": "Bearer " + user.api_key }
    }).done(function (resp) {
        if (resp && resp.success) {
            renderEMLReport(resp.data)
        } else {
            emlError((resp && resp.message) || "分析失败")
        }
    }).fail(function (xhr) {
        emlError((xhr.responseJSON && xhr.responseJSON.message) || "分析请求失败")
    })

    function emlError(m) {
        $("#analyzing").hide()
        Swal.fire({ title: "分析失败", text: m, type: "error" })
    }
}

function authBadge(v) {
    var lv = String(v || "").toLowerCase()
    var cls = "ea-flag-info", label = v || "无"
    if (lv === "pass") { cls = "ea-flag-ok" }
    else if (lv === "fail" || lv === "softfail" || lv === "permerror") { cls = "" }
    return '<span class="ea-flag ' + cls + '">' + escapeHtml(label) + "</span>"
}

function renderEMLReport(rep) {
    rep = rep || {}

    /* —— 判定区 —— */
    var lv = EML_LEVELS[rep.level] ? rep.level : "低危"
    var color = EML_LEVELS[lv]
    var deg = Math.min(360, (rep.score || 0) * 3.6)
    $("#scoreRing").css("background",
        "conic-gradient(" + color + " " + deg + "deg, var(--bg-tertiary) " + deg + "deg)")
    $("#scoreValue").text(rep.score || 0).css("color", color)
    var badge = $("#levelBadge").text(lv).css({ background: color, color: "#fff" })
    $("#vSubject").text(rep.subject || "（无主题）")
    $("#vFrom").text("发件人：" + (rep.from_display ? rep.from_display + " " : "") + "<" + (rep.from_addr || rep.from || "未知") + ">")
    $("#vDate").text(rep.date ? "时间：" + rep.date : "")
    if (rep.platform_matches && rep.platform_matches.length) {
        $("#vPlatform").show()
        $("#vPlatformDetail").show().text("命中活动：" + rep.platform_matches.join("；"))
    } else {
        $("#vPlatform").hide()
        $("#vPlatformDetail").hide()
    }

    /* —— 基本信息 —— */
    var rows = [
        ["邮件 ID", rep.message_id],
        ["收件人", (rep.to || []).join("，")],
        ["抄送", (rep.cc || []).join("，")],
        ["Reply-To", rep.reply_to],
        ["Return-Path", rep.return_path]
    ]
    var html = ""
    $.each(rows, function (i, r) {
        html += "<tr><td>" + r[0] + "</td><td>" + (r[1] ? escapeHtml(r[1]) : "--") + "</td></tr>"
    })
    $("#infoTable").html(html)

    /* —— 发件认证 —— */
    $("#authRows").html(
        "<tr><td>SPF</td><td>" + authBadge(rep.auth && rep.auth.spf) + "</td></tr>" +
        "<tr><td>DKIM</td><td>" + authBadge(rep.auth && rep.auth.dkim) + "</td></tr>" +
        "<tr><td>DMARC</td><td>" + authBadge(rep.auth && rep.auth.dmarc) + "</td></tr>")
    if (rep.auth && rep.auth.header) {
        $("#authRaw").show().text(rep.auth.header)
    } else {
        $("#authRaw").hide()
    }

    /* —— 发件链路（倒序：源头在前） —— */
    var hops = rep.hops || [], hopHtml = ""
    for (var i = hops.length - 1; i >= 0; i--) {
        var h = hops[i]
        hopHtml += "<li><b>" + escapeHtml(h.from || "?") + "</b> → <b>" + escapeHtml(h.by || "?") + "</b>"
        if (h.with) hopHtml += "（" + escapeHtml(h.with) + "）"
        if (h.for) hopHtml += " 收件 " + escapeHtml(h.for)
        if (h.date) hopHtml += "<br><span style=\"font-size:11.5px;color:var(--text-muted);\">" + escapeHtml(h.date) + "</span>"
        hopHtml += "</li>"
    }
    $("#hopList").html(hopHtml || "<li style=\"list-style:none;margin-left:-22px;color:var(--text-muted);\">无 Received 中继记录（本地生成或被剥离）</li>")

    /* —— 评分明细 —— */
    var sig = rep.signals || [], sigHtml = ""
    if (!sig.length) {
        sigHtml = "<tr><td colspan=\"2\" class=\"ea-empty\">未触发任何风险信号</td></tr>"
    } else {
        $.each(sig, function (i, s) {
            var w = Math.max(8, Math.min(200, s.points * 6))
            sigHtml += "<tr><td><span class=\"ea-sig-bar\" style=\"width:" + w + "px;\"></span>" +
                escapeHtml(s.label) + "</td><td style=\"width:48px;text-align:right;font-family:var(--font-family-mono);color:#D4380D;\">+" + s.points + "</td></tr>"
        })
    }
    $("#signalTable").html(sigHtml)

    /* —— 链接清单 —— */
    var links = rep.links || [], linkHtml = ""
    if (!links.length) {
        linkHtml = "<tr><td colspan=\"4\" class=\"ea-empty\">未发现链接</td></tr>"
    } else {
        $.each(links, function (i, l) {
            var flags = ""
            $.each(l.flags || [], function (j, f) {
                flags += '<span class="ea-flag">' + escapeHtml(f) + "</span>"
            })
            linkHtml += "<tr><td style=\"font-family:var(--font-family-mono);font-size:12px;\">" + escapeHtml(l.url) + "</td>" +
                "<td>" + (l.text ? escapeHtml(l.text) : "--") + "</td>" +
                "<td>" + l.count + "</td>" +
                "<td>" + (flags || '<span class="ea-flag ea-flag-ok">无异常</span>') + "</td></tr>"
        })
    }
    $("#linkTable").html(linkHtml)

    /* —— 附件清单 —— */
    var atts = rep.attachments || [], attHtml = ""
    if (!atts.length) {
        attHtml = "<tr><td colspan=\"4\" class=\"ea-empty\">无附件</td></tr>"
    } else {
        $.each(atts, function (i, a) {
            var flags = ""
            $.each(a.flags || [], function (j, f) {
                flags += '<span class="ea-flag">' + escapeHtml(f) + "</span>"
            })
            attHtml += "<tr><td>" + escapeHtml(a.filename || "（未命名）") + "</td>" +
                "<td>" + escapeHtml(a.content_type || "--") + "</td>" +
                "<td>" + fmtSize(a.size) + "</td>" +
                "<td>" + (flags || '<span class="ea-flag ea-flag-ok">无异常</span>') + "</td></tr>"
        })
    }
    $("#attTable").html(attHtml)

    /* —— 正文 —— */
    $("#paneText").text(rep.text_body || "（无纯文本部分）")
    $("#paneSource").text(rep.raw_source || "")
    document.getElementById("panePreview").srcdoc = sanitizeForPreview(rep.html_body || "<p style=\"color:#999;padding:20px;\">（无 HTML 部分）</p>")

    /* 复位页签并展示报告 */
    $(".ea-tab").removeClass("active").filter('[data-pane="paneText"]').addClass("active")
    $("#paneText").show()
    $("#panePreview,#paneSource").hide()

    $("#analyzing").hide()
    // 换了新邮件：清掉上一封的 AI 研判结果
    $("#aiResult").hide().html("")
    $("#aiIdle").show()
    $("#report").show()
    $('html,body').animate({ scrollTop: $("#report").offset().top - 60 }, 200)
}

// HTML 预览净化：去脚本/表单/外链请求，配合 sandbox="" 的 iframe 双保险，
// 保证预览不执行任何代码、不触达任何远程资源（防跟踪像素回传）
function sanitizeForPreview(html) {
    return String(html)
        .replace(/<script[\s\S]*?<\/script>/gi, "")
        .replace(/<style[\s\S]*?<\/style>/gi, "")
        .replace(/<iframe[\s\S]*?<\/iframe>/gi, "")
        .replace(/<\/?(iframe|object|embed|form|input|button|select|textarea|link|meta|base|script)\b[^>]*>/gi, "")
        .replace(/\son\w+\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]+)/gi, "")
        .replace(/\s(href|src|action|background)\s*=\s*(?:"\s*(?:https?:)?\/\/[^"]*"|'\s*(?:https?:)?\/\/[^']*'|(?:https?:)?\/\/[^\s>]+)/gi, ' $1="#"')
        .replace(/javascript:/gi, "")
}

/* ========== AI 深度研判（第二意见） ========== */
var AI_VERDICTS = {
    phishing: { label: "高度危险", color: "#E53935" },
    suspicious: { label: "可疑", color: "#FA541C" },
    benign: { label: "未见异常", color: "#52C41A" },
    unsure: { label: "存疑", color: "#8C8C8C" }
}

function aiAnalyze() {
    if (!emlFile) {
        Swal.fire({ title: "请先选择邮件", text: "AI 研判基于已上传的邮件文件", type: "info" })
        return
    }
    var btn = $("#aiBtn").prop("disabled", true)
    btn.html('<i class="fas fa-spinner fa-spin"></i> AI 研判中…')
    var fd = new FormData()
    fd.append("file", emlFile)
    $.ajax({
        url: "/api/eml/ai-analyze",
        method: "POST",
        data: fd,
        processData: false,
        contentType: false,
        timeout: 120000,
        headers: { "Authorization": "Bearer " + user.api_key }
    }).done(function (resp) {
        if (resp && resp.success) {
            renderAIResult(resp.data)
        } else {
            Swal.fire({ title: "AI 研判失败", text: (resp && resp.message) || "未知错误", type: "error" })
        }
    }).fail(function (xhr) {
        Swal.fire({ title: "AI 研判失败", text: (xhr.responseJSON && xhr.responseJSON.message) || "请求失败", type: "error" })
    }).always(function () {
        btn.prop("disabled", false).html('<i class="fas fa-robot"></i> 开始 AI 研判')
    })
}

function renderAIResult(d) {
    d = d || {}
    var v = AI_VERDICTS[d.verdict] || AI_VERDICTS.unsure
    var html = '<div class="ea-ai-verdict">' +
        '<span class="ea-ai-badge" style="background:' + v.color + ';">' + v.label + "</span>" +
        '<span class="ea-ai-conf">置信度 <b style="color:' + v.color + ';">' + (d.confidence || 0) + '%</b>' +
        '<span class="ea-ai-conf-track"><span class="ea-ai-conf-fill" style="width:' + (d.confidence || 0) + '%;"></span></span></span>'
    if (d.attack_type) {
        html += '<span class="ea-ai-conf">类型：<b style="color:var(--text-primary);">' + escapeHtml(d.attack_type) + "</b></span>"
    }
    html += "</div>"
    if (d.reasoning) {
        html += '<div class="ea-ai-sec"><b>研判结论</b><br>' + escapeHtml(d.reasoning).replace(/\n/g, "<br>") + "</div>"
    }
    if (d.indicators && d.indicators.length) {
        html += '<div class="ea-ai-sec"><b>语义指标</b><ul>'
        $.each(d.indicators, function (i, it) { html += "<li>" + escapeHtml(it) + "</li>" })
        html += "</ul></div>"
    }
    if (d.advice) {
        html += '<div class="ea-ai-sec"><b>处置建议</b><br>' + escapeHtml(d.advice).replace(/\n/g, "<br>") + "</div>"
    }
    $("#aiIdle").hide()
    $("#aiResult").html(html).show()
}

$(document).ready(function () {
    $("#pickBtn").on("click", function (e) { e.stopPropagation(); $("#emlFile").trigger("click") })
    // 注意：file input 放在拖拽区内，程序化触发的 click 会冒泡回来，
    // 必须忽略源自 input 自身的事件，否则同步递归会打爆调用栈
    $("#dropZone").on("click", function (e) {
        if (e.target === $("#emlFile")[0]) return
        $("#emlFile").trigger("click")
    })
        .on("dragover", function (e) { e.preventDefault(); $(this).addClass("ea-drag") })
        .on("dragleave", function () { $(this).removeClass("ea-drag") })
        .on("drop", function (e) {
            e.preventDefault(); $(this).removeClass("ea-drag")
            if (e.originalEvent.dataTransfer.files.length) {
                selectEMLFile(e.originalEvent.dataTransfer.files[0])
            }
        })
    $("#emlFile").on("change", function () {
        if (this.files.length) selectEMLFile(this.files[0])
    })
    $("#analyzeBtn").on("click", analyzeEML)
    $("#aiBtn").on("click", aiAnalyze)

    $(".ea-tab").on("click", function () {
        $(".ea-tab").removeClass("active")
        $(this).addClass("active")
        $("#paneText,#panePreview,#paneSource").hide()
        $("#" + $(this).data("pane")).show()
    })
})
