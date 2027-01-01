var map = null
var doPoll = true;

// statuses is a helper map to point result statuses to ui classes
var statuses = {
    "Email Sent": {
        color: "#4CAF50",
        label: "label-success",
        icon: "fa-envelope",
        name: "已发送"
    },
    "Emails Sent": {
        color: "#4CAF50",
        label: "label-success",
        icon: "fa-envelope",
        name: "已发送"
    },
    "Email Bounced": {
        color: "#E53935",
        label: "label-danger",
        icon: "fa-triangle-exclamation",
        name: "投递失败（退信）"
    },
    "In progress": {
        label: "label-primary",
        name: "进行中"
    },
    "Queued": {
        label: "label-info",
        name: "队列中"
    },
    "Completed": {
        label: "label-success",
        name: "已完成"
    },
    "Email Opened": {
        color: "#FFB300",
        label: "label-warning",
        icon: "fa-envelope-open",
        name: "已打开"
    },
    "Clicked Link": {
        color: "#FA541C",
        label: "label-clicked",
        icon: "fa-mouse-pointer",
        name: "已点击"
    },
    "Success": {
        color: "#E53935",
        label: "label-danger",
        icon: "fa-exclamation",
        name: "成功"
    },
    "Email Reported": {
        color: "#06B6D4",
        label: "label-info",
        icon: "fa-bullhorn",
        name: "已报告"
    },
    "Error": {
        color: "#8C8C8C",
        label: "label-default",
        icon: "fa-times",
        name: "错误"
    },
    "Error Sending Email": {
        color: "#8C8C8C",
        label: "label-default",
        icon: "fa-times",
        name: "发送失败"
    },
    "Submitted Data": {
        color: "#E53935",
        label: "label-danger",
        icon: "fa-exclamation",
        name: "已提交"
    },
    "Unknown": {
        color: "#8C8C8C",
        label: "label-default",
        icon: "fa-question",
        name: "未知"
    },
    "Attachment Opened": {
        color: "#8B5CF6",
        label: "label-purple",
        icon: "fa-paperclip",
        name: "已下载附件"
    },
    "Attachment Executed": {
        color: "#9333EA",
        label: "label-purple",
        icon: "fa-file-circle-check",
        name: "已执行附件"
    },
    "Page Rendered": {
        color: "#0EA5E9",
        label: "label-info",
        icon: "fa-circle-check",
        name: "已渲染确认"
    },
    "Sending": {
        color: "#FA541C",
        label: "label-primary",
        icon: "fa-spinner",
        name: "发送中"
    },
    "Retrying": {
        color: "#8C8C8C",
        label: "label-default",
        icon: "fa-clock-o",
        name: "重试中"
    },
    "Scheduled": {
        color: "#FA541C",
        label: "label-primary",
        icon: "fa-clock-o",
        name: "已计划"
    },
    "Campaign Created": {
        label: "label-success",
        icon: "fa-rocket",
        name: "活动已创建"
    },
    "Training Completed": {
        color: "#52C41A",
        label: "label-success",
        icon: "fa-graduation-cap",
        name: "已完成培训"
    },
    "Training Sent": {
        color: "#1890FF",
        label: "label-primary",
        icon: "fa-paper-plane",
        name: "培训已派发"
    },
    "Training Viewed": {
        color: "#FFB300",
        label: "label-warning",
        icon: "fa-eye",
        name: "培训已查看"
    },
    "Proxied request": {
        color: "#8C8C8C",
        label: "label-default",
        icon: "fa-random",
        name: "代理请求"
    }
}

var statusMapping = {
    "Email Sent": "sent",
    "Email Opened": "opened",
    "Clicked Link": "clicked",
    "Submitted Data": "submitted_data",
    "Email Reported": "reported",
}

// This is an underwhelming attempt at an enum
// until I have time to refactor this appropriately.
var progressListing = [
    "Email Sent",
    "Email Opened",
    "Clicked Link",
    "Submitted Data"
]

var campaign = {}
var bubbles = []

function dismiss() {
    $("#modal\\.flashes").empty()
    $("#modal").modal('hide')
    $("#resultsTable").dataTable().DataTable().clear().draw()
}

// Deletes a campaign after prompting the user
function deleteCampaign() {
    Swal.fire({
        title: "确定要删除吗？",
        text: "此操作将删除该活动，且无法撤销！",
        type: "warning",
        animation: false,
        showCancelButton: true,
        confirmButtonText: "删除活动",
        cancelButtonText: "取消",
        confirmButtonColor: BrandTheme.primary,
        reverseButtons: true,
        allowOutsideClick: false,
        showLoaderOnConfirm: true,
        preConfirm: function () {
            return new Promise(function (resolve, reject) {
                api.campaignId.delete(campaign.id)
                    .success(function (msg) {
                        resolve()
                    })
                    .error(function (data) {
                        reject(data.responseJSON.message)
                    })
            })
        }
    }).then(function (result) {
        if (result.value) {
            Swal.fire(
                '已删除！',
                '该活动已被删除！',
                'success'
            ).then(function () {
                location.href = '/campaigns'
            });
        }
    })
}

// Completes a campaign after prompting the user
function completeCampaign() {
    Swal.fire({
        title: "确定要完成吗？",
        text: "系统将停止处理该活动的后续事件",
        type: "warning",
        animation: false,
        showCancelButton: true,
        confirmButtonText: "完成活动",
        cancelButtonText: "取消",
        confirmButtonColor: BrandTheme.primary,
        reverseButtons: true,
        allowOutsideClick: false,
        showLoaderOnConfirm: true,
        preConfirm: function () {
            return new Promise(function (resolve, reject) {
                api.campaignId.complete(campaign.id)
                    .success(function (msg) {
                        resolve()
                    })
                    .error(function (data) {
                        reject(data.responseJSON.message)
                    })
            })
        }
    }).then(function (result) {
        if (result.value){
            Swal.fire(
                '已完成！',
                '该活动已标记为完成！',
                'success'
            );
            $('#complete_button')[0].disabled = true;
            $('#complete_button').text('已完成')
            doPoll = false;
        }
    })
}

// Exports campaign results as a CSV file
function exportAsCSV(scope) {
    exportHTML = $("#exportButton").html()
    var csvScope = null
    var filename = campaign.name + ' - ' + capitalize(scope) + '.csv'
    switch (scope) {
        case "results":
            csvScope = campaign.results
            break;
        case "events":
            csvScope = campaign.timeline
            break;
    }
    if (!csvScope) {
        return
    }
    $("#exportButton").html('<i class="fas fa-spinner fa-spin"></i>')
    var csvString = Papa.unparse(csvScope, {
        'escapeFormulae': true
    })
    var csvData = new Blob(["\uFEFF" + csvString], {
        type: 'text/csv;charset=utf-8;'
    });
    if (navigator.msSaveBlob) {
        navigator.msSaveBlob(csvData, filename);
    } else {
        var csvURL = window.URL.createObjectURL(csvData);
        var dlLink = document.createElement('a');
        dlLink.href = csvURL;
        dlLink.setAttribute('download', filename)
        document.body.appendChild(dlLink)
        dlLink.click();
        document.body.removeChild(dlLink)
    }
    $("#exportButton").html(exportHTML)
}

// 提交数据字段排序：username / password 提到最前（先账号后密码，符合阅读直觉），
// 其余字段按字母序。后端 JSON 键按字母排，password 会排在 username 前面
function payloadKeys(payload) {
    return Object.keys(payload).sort(function (a, b) {
        var rank = function (k) {
            if (k == "username") return 0
            if (k == "password") return 1
            return 2
        }
        var ra = rank(a), rb = rank(b)
        if (ra != rb) return ra - rb
        return a < b ? -1 : (a > b ? 1 : 0)
    })
}

function replay(event_idx) {
    request = campaign.timeline[event_idx]
    details = JSON.parse(request.details)
    url = null
    form = $('<form>').attr({
        method: 'POST',
        target: '_blank',
    })
    /* Create a form object and submit it */
    $.each(payloadKeys(details.payload), function (i, param) {
        if (param == "rid" || param == "_it_hp" || param == "_elapsed_ms") {
            return true;
        }
        if (param == "__original_url") {
            url = details.payload[param];
            return true;
        }
        $('<input>').attr({
            name: param,
        }).val(details.payload[param]).appendTo(form);
    })
    /* Ensure we know where to send the user */
    // Prompt for the URL
    Swal.fire({
        title: '请输入凭据提交的目标地址',
        input: 'text',
        showCancelButton: true,
        cancelButtonText: "取消",
        inputPlaceholder: "http://example.com/login",
        inputValue: url || "",
        inputValidator: function (value) {
            return new Promise(function (resolve, reject) {
                if (value) {
                    resolve();
                } else {
                    reject('请输入有效的URL地址。');
                }
            });
        }
    }).then(function (result) {
        if (result.value){
            url = result.value
            submitForm()
        }
    })
    return
    submitForm()

    function submitForm() {
        form.attr({
            action: url
        })
        form.appendTo('body').submit().remove()
    }
}

/**
 * Returns an HTML string that displays the OS and browser that clicked the link
 * or submitted credentials.
 *
 * @param {object} event_details - The "details" parameter for a campaign
 *  timeline event
 *
 */
// UA 补充识别表：内置的 ua-parser-js 为 2016 年 v0.7.18，无法识别
// 新版 Edge / 微信内置 / 国产浏览器 / 鸿蒙等，这里按 UA 子串叠加修正。
// 每项: [UA 子串, 显示名, 图标, 版本正则]
var uaBrowserOverrides = [
    ['MicroMessenger', '微信内置浏览器', 'weixin', /MicroMessenger\/([\d.]+)/],
    ['QQBrowser', 'QQ 浏览器', 'qq', /QQBrowser\/([\d.]+)/],
    ['MQQBrowser', 'QQ 浏览器', 'qq', /MQQBrowser\/([\d.]+)/],
    ['Edg/', 'Edge', 'edge', /Edg\/([\d.]+)/],
    ['HuaweiBrowser', '华为浏览器', 'globe', /HuaweiBrowser\/([\d.]+)/],
    ['HeyTapBrowser', 'OPPO 浏览器', 'globe', /HeyTapBrowser\/([\d.]+)/],
    ['VivoBrowser', 'vivo 浏览器', 'globe', /VivoBrowser\/([\d.]+)/],
    ['MiuiBrowser', '小米浏览器', 'globe', /MiuiBrowser\/([\d.]+)/],
    ['Quark', '夸克浏览器', 'globe', /Quark\/([\d.]+)/],
    ['UCBrowser', 'UC 浏览器', 'globe', /UCBrowser\/([\d.]+)/],
    ['BIDUBrowser', '百度浏览器', 'globe', /BIDUBrowser\/([\d.]+)/],
    ['MetaSr', '搜狗浏览器', 'globe', /MetaSr\s*([\d.]+)/],
    ['360SE', '360 安全浏览器', 'globe', /360SE\s*([\d.]+)/],
    ['360EE', '360 极速浏览器', 'globe', /360EE\s*([\d.]+)/],
    ['SamsungBrowser', '三星浏览器', 'globe', /SamsungBrowser\/([\d.]+)/],
    ['YaBrowser', 'Yandex 浏览器', 'globe', /YaBrowser\/([\d.]+)/],
    ['OPR/', 'Opera', 'opera', /OPR\/([\d.]+)/],
    ['Firefox', 'Firefox', 'firefox-browser', /Firefox\/([\d.]+)/]
]
// 浏览器名 -> 图标（ua-parser 已识别的名字直接映射）
var uaBrowserIcons = {
    'chrome': 'chrome', 'safari': 'safari', 'opera': 'opera', 'edge': 'edge',
    'ie': 'internet-explorer', 'firefox': 'firefox-browser', 'wechat': 'weixin',
    'micromessenger': 'weixin', 'mobile safari': 'safari', 'qq': 'qq'
}
// 品牌图标用 fab 前缀，其余用 fas
var faBrandIcons = ['chrome', 'safari', 'edge', 'opera', 'internet-explorer',
    'firefox-browser', 'weixin', 'qq', 'android', 'apple', 'windows', 'linux']
var iconPrefix = function (icon) {
    return faBrandIcons.indexOf(icon) !== -1 ? 'fab' : 'fas'
}

/**
 * Returns an HTML string that displays the OS and browser that clicked the link
 * or submitted credentials.
 *
 * @param {object} event_details - The "details" parameter for a campaign
 *  timeline event
 *
 */
var renderDevice = function (event_details) {
    if (!event_details || !event_details.browser) return ''
    var b = event_details.browser
    var uaString = b['user-agent'] || ''

    var osName = '', osVersion = '', deviceType = '', deviceVendor = ''
    var browserName = '', browserVersion = '', browserIcon = 'info-circle'

    if (uaString && typeof UAParser !== 'undefined') {
        var ua = UAParser(uaString)
        if (ua.os && ua.os.name) { osName = ua.os.name; osVersion = ua.os.version || '' }
        if (ua.device && ua.device.type) { deviceType = ua.device.type }
        if (ua.device && ua.device.vendor) { deviceVendor = ua.device.vendor.toLowerCase() }
        if (ua.browser && ua.browser.name) {
            browserName = ua.browser.name.replace('Mobile ', '')
            browserVersion = ua.browser.version || ''
        }
        // 叠加补充识别（优先级高于旧库结论）
        var lua = uaString.toLowerCase()
        for (var i = 0; i < uaBrowserOverrides.length; i++) {
            if (lua.indexOf(uaBrowserOverrides[i][0].toLowerCase()) !== -1) {
                browserName = uaBrowserOverrides[i][1]
                browserIcon = uaBrowserOverrides[i][2]
                var m = uaString.match(uaBrowserOverrides[i][3])
                browserVersion = m ? m[1] : ''
                break
            }
        }
        // 鸿蒙系统（旧库会误判为 Android）
        if (/HarmonyOS/i.test(uaString)) {
            osName = 'HarmonyOS'
            var hm = uaString.match(/HarmonyOS\/([\d.]+)/)
            osVersion = (hm && hm[1]) ? hm[1] : ''
            if (!deviceType) deviceType = 'mobile'
        }
        // 旧库图标名未覆盖时按名字映射
        if (browserName && browserIcon === 'info-circle') {
            var key = browserName.toLowerCase()
            if (uaBrowserIcons[key]) {
                browserIcon = uaBrowserIcons[key]
            } else if (/chrome/i.test(key)) {
                browserIcon = 'chrome'
            } else if (/safari/i.test(key)) {
                browserIcon = 'safari'
            }
        }
    } else if (b.name) {
        // 旧格式数据（无原始 UA，仅结构化字段，如历史种子数据）
        browserName = b.name
        browserVersion = b.version || ''
        if (b.os) { osName = b.os }
        var lkey = (b.name || '').toLowerCase()
        browserIcon = uaBrowserIcons[lkey] || (/chrome/i.test(lkey) ? 'chrome' : 'info-circle')
        deviceType = /windows|mac|linux/i.test(b.os || '') ? '' : 'mobile'
    } else {
        return ''
    }

    if (!osName && !browserName) return ''

    var detailsString = '<div class="timeline-device-details">'

    var deviceIcon = 'laptop'
    if (deviceType == 'tablet' || deviceType == 'mobile') deviceIcon = deviceType
    if (deviceVendor == 'microsoft') deviceVendor = 'windows'
    if (osName == 'Mac OS' || osName == 'iOS' || osName == 'Mac OS X') deviceVendor = 'apple'
    if (osName == 'Windows') deviceVendor = 'windows'

    var deviceName = osName || '未知系统'
    if (deviceVendor && event_details.browser['user-agent'] && uaString &&
        /\(([^)]+)\)/.test(uaString)) {
        // 尽量还原具体机型（Build 信息里通常含 vendor model）
        var inner = uaString.match(/\(([^)]+)\)/)[1]
        var modelMatch = inner.match(/;\s*([A-Za-z][A-Za-z0-9_-]{2,20})\s+Build/)
        if (modelMatch && !/android|windows/i.test(modelMatch[1])) {
            deviceName = modelMatch[1] + ' · ' + deviceName
        }
    }
    if (osVersion) deviceName += ' ' + osVersion

    detailsString += '<div class="timeline-device-os"><i class="fas fa-' + escapeHtml(deviceIcon) + '" title="设备类型"></i>' +
        ' ' + escapeHtml(deviceName) + '</div>'

    if (browserName) {
        var verText = browserVersion ? ' ' + browserVersion : ''
        detailsString += '<div class="timeline-device-browser"><i class="' + iconPrefix(browserIcon) + ' fa-' + escapeHtml(browserIcon) + '" title="浏览器"></i>' +
            ' ' + escapeHtml(browserName + verText) + '</div>'
    }

    detailsString += '</div>'
    return detailsString
}

function renderTimeline(data) {
    try {
    record = {
        "id": data[0],
        "last_name": data[2],
        "first_name": data[3],
        "email": data[4],
        "position": data[5],
        "status": data[6],
        "reported": data[7],
        "send_date": data[8]
    }
    var displayName = (escapeHtml(record.last_name) || '') + (escapeHtml(record.first_name) || '');
    if (!displayName) displayName = escapeHtml(record.email);
    results = '<div class="timeline">' +
        '<h6>' + displayName + ' 的时间线' +
        '</h6><span class="subtitle">邮箱: ' + escapeHtml(record.email) +
        '<br>结果ID: ' + escapeHtml(record.id) + '</span>' +
        '<div class="timeline-graph">'
    $.each(campaign.timeline, function (i, event) {
        if (!event.email || event.email == record.email) {
            var st = statuses[event.message] || { label: "label-default", icon: "fa-question", name: event.message };
            results += '<div class="timeline-entry">' +
                '    <div class="timeline-bar"></div>'
            results +=
                '    <div class="timeline-icon ' + st.label + '">' +
                '    <i class="fas ' + st.icon + '"></i></div>' +
                '    <div class="timeline-message">' + (st.name || escapeHtml(event.message)) +
                '    <span class="timeline-date">' + moment.utc(event.time).local().format('YYYY-MM-DD HH:mm:ss') + '</span>'
            if (event.details) {
                var details;
                try { details = JSON.parse(event.details); } catch(e) { details = {}; }
                // 追踪准确性：疑似机器人/安全网关沙箱标记（悬停查看触发原因）
                if (details.browser && (details.browser.suspected_bot || details.browser.honeypot_filled)) {
                    var botReason = details.browser.suspected_bot || 'honeypot';
                    var botTitle = '触发原因: ' + botReason;
                    if (details.browser.asn_org) { botTitle += ' | ASN: ' + details.browser.asn_org; }
                    if (details.browser.submit_ms) { botTitle += ' | 提交耗时: ' + details.browser.submit_ms + 'ms'; }
                    results += ' <span class="label label-warning" style="margin-left:6px" title="' + escapeHtml(botTitle) + '"><i class="fas fa-robot"></i> 疑似沙箱/机器人</span>'
                }
                // 发送凭据：SMTP 会话完整完成的证据（悬停徽标可看 Message-ID）
                if (event.message == "Email Sent" && details.browser && details.browser.message_id) {
                    var sb = details.browser
                    var evBits = []
                    if (sb.smtp_host) evBits.push('SMTP ' + escapeHtml(sb.smtp_host))
                    evBits.push('第 ' + escapeHtml(sb.attempts || '1') + ' 次尝试送达')
                    if (sb.duration_ms) evBits.push('会话耗时 ' + escapeHtml(sb.duration_ms) + 'ms')
                    results += ' <span class="label label-success" style="margin-left:6px" title="Message-ID: ' + escapeHtml(sb.message_id) + '"><i class="fas fa-circle-check"></i> SMTP 已接受</span>'
                    results += '<div class="timeline-date" style="margin-top:2px">' + evBits.join(' · ') + '</div>'
                }
                if (event.message == "Clicked Link" || event.message == "Submitted Data") {
                    var deviceView = renderDevice(details);
                    if (deviceView) {
                        results += deviceView
                    }
                }
                if (event.message == "Submitted Data") {
                    results += '<div class="timeline-replay-button"><button onclick="replay(' + i + ')" class="btn btn-success">'
                    results += '<i class="fas fa-arrows-rotate"></i> 重放凭据</button></div>'
                    results += '<div class="timeline-event-details"><i class="fas fa-caret-right"></i> 查看提交数据</div>'
                }
                if (details.payload) {
                    results += '<div class="timeline-event-results">'
                    results += '    <table class="table table-condensed table-bordered table-striped">'
                    results += '        <thead><tr><th>参数</th><th>值</th></tr></thead><tbody>'
                    $.each(payloadKeys(details.payload), function (j, param) {
                        if (param == "rid" || param == "_it_hp" || param == "_elapsed_ms") {
                            return true;
                        }
                        results += '    <tr>'
                        results += '        <td>' + escapeHtml(param) + '</td>'
                        results += '        <td>' + escapeHtml(details.payload[param]) + '</td>'
                        results += '    </tr>'
                    })
                    results += '       </tbody></table>'
                    results += '</div>'
                }
                if (details.error) {
                    results += '<div class="timeline-event-details"><i class="fas fa-caret-right"></i> 查看错误详情</div>'
                    results += '<div class="timeline-event-results">'
                    results += '<span class="label label-default">错误</span> ' + escapeHtml(details.error)
                    results += '</div>'
                }
            }
            results += '</div></div>'
        }
    })
    // Add the scheduled send event at the bottom
    if (record.status == "Scheduled" || record.status == "Retrying") {
        var rst = statuses[record.status] || { label: "label-info", icon: "fa-clock", name: record.status };
        results += '<div class="timeline-entry">' +
            '    <div class="timeline-bar"></div>'
        results +=
            '    <div class="timeline-icon ' + rst.label + '">' +
            '    <i class="fas ' + rst.icon + '"></i></div>' +
            '    <div class="timeline-message">' + (rst.name || record.status) + ": " + record.send_date + '</span>'
    }
    results += '</div></div>'
    return results
    } catch(e) {
        console.log('renderTimeline error:', e.message, e.stack);
        return '<div class="timeline"><p style="color:var(--text-muted);padding:16px;">时间线加载失败: ' + escapeHtml(e.message) + '</p></div>';
    }
}

var renderTimelineChart = function (chartopts) {
    return Highcharts.chart('timeline_chart', {
        chart: {
            zoomType: 'x',
            type: 'line',
            height: "200px"
        },
        title: {
            text: '活动时间线'
        },
        xAxis: {
            type: 'datetime',
            dateTimeLabelFormats: {
                second: '%H:%M:%S',
                minute: '%H:%M',
                hour: '%H:%M',
                day: '%Y-%m-%d',
                week: '%Y-%m-%d',
                month: '%Y-%m'
            }
        },
        yAxis: {
            min: 0,
            max: 2,
            visible: false,
            tickInterval: 1,
            labels: {
                enabled: false
            },
            title: {
                text: ""
            }
        },
        tooltip: {
            formatter: function () {
                return Highcharts.dateFormat('%Y-%m-%d %H:%M:%S', new Date(this.x)) +
                    '<br>事件: ' + this.point.message + '<br>邮箱: <b>' + this.point.email + '</b>'
            }
        },
        legend: {
            enabled: false
        },
        plotOptions: {
            series: {
                marker: {
                    enabled: true,
                    symbol: 'circle',
                    radius: 3
                },
                cursor: 'pointer',
            },
            line: {
                states: {
                    hover: {
                        lineWidth: 1
                    }
                }
            }
        },
        credits: {
            enabled: false
        },
        series: [{
            data: chartopts['data'],
            dashStyle: "shortdash",
            color: "#cccccc",
            lineWidth: 1,
            turboThreshold: 0
        }]
    })
}

/* Renders a pie chart using the provided chartops */
var renderPieChart = function (chartopts) {
    if (!chartopts['colors'] || chartopts['colors'].length < 2) {
        chartopts['colors'] = ['#dddddd', '#dddddd'];
    } else {
        var emptyColor = getComputedStyle(document.documentElement).getPropertyValue('--chart-empty').trim() || '#E2E8F0';
        chartopts['colors'][1] = emptyColor;
    }
    return Highcharts.chart(chartopts['elemId'], {
        chart: {
            type: 'pie',
            events: {
                load: function () {
                    var chart = this,
                        rend = chart.renderer,
                        pie = chart.series[0],
                        left = chart.plotLeft + pie.center[0],
                        top = chart.plotTop + pie.center[1];
                    this.innerText = rend.text(chartopts['data'][0].count, left, top).
                    attr({
                        'text-anchor': 'middle',
                        'font-size': '24px',
                        'font-weight': 'bold',
                        'fill': chartopts['colors'][0],
                        'font-family': 'Helvetica,Arial,sans-serif'
                    }).add();
                },
                render: function () {
                    this.innerText.attr({
                        text: chartopts['data'][0].count
                    })
                }
            }
        },
        title: {
            text: chartopts['title']
        },
        plotOptions: {
            pie: {
                innerSize: '80%',
                dataLabels: {
                    enabled: false
                }
            }
        },
        credits: {
            enabled: false
        },
        tooltip: {
            formatter: function () {
                if (this.key == undefined) {
                    return false
                }
                return '<span style="color:' + this.color + '">●</span>' + this.point.name + ': <b>' + this.y + '%</b><br/>'
            }
        },
        series: [{
            data: chartopts['data'],
            colors: chartopts['colors'],
        }]
    })
}

/* Updates the bubbles on the map

@param {campaign.result[]} results - The campaign results to process
*/
/**
 * Creates a status label for use in the results datatable
 * @param {string} status
 * @param {moment(datetime)} send_date
 */
function createStatusLabel(status, send_date) {
    var label = statuses[status].label || "label-default";
    var statusName = statuses[status].name || status;
    var statusColumn = "<span class=\"label " + label + "\">" + statusName + "</span>"
    // Add the tooltip if the email is scheduled to be sent
    if (status == "Scheduled" || status == "Retrying") {
        var sendDateMessage = "计划发送时间: " + send_date
        statusColumn = "<span class=\"label " + label + "\" data-toggle=\"tooltip\" data-placement=\"top\" data-html=\"true\" title=\"" + sendDateMessage + "\">" + statusName + "</span>"
    }
    return statusColumn
}

/* poll - Queries the API and updates the UI with the results
 *
 * Updates:
 * * Timeline Chart
 * * Email (Donut) Chart
 * * Map Bubbles
 * * Datatables
 */
function poll() {
    api.campaignId.results(campaign.id)
        .success(function (c) {
            campaign = c
            /* Update the timeline */
            var timeline_series_data = []
            $.each(campaign.timeline, function (i, event) {
                var event_date = moment.utc(event.time).local()
                timeline_series_data.push({
                    email: event.email,
                    message: event.message,
                    x: event_date.valueOf(),
                    y: 1,
                    marker: {
                        // 未知事件类型兜底，避免整页图表因缺键 TypeError 崩掉
                        fillColor: (statuses[event.message] || { color: "#8C8C8C" }).color
                    }
                })
            })
            var timeline_chart = $("#timeline_chart").highcharts()
            timeline_chart.series[0].update({
                data: timeline_series_data
            })
            /* Update the results donut chart */
            var email_series_data = {}
            // Load the initial data
            Object.keys(statusMapping).forEach(function (k) {
                email_series_data[k] = 0
            });
            $.each(campaign.results, function (i, result) {
                email_series_data[result.status]++;
                if (result.reported) {
                    email_series_data['Email Reported']++
                }
                // Backfill status values
                var step = progressListing.indexOf(result.status)
                for (var i = 0; i < step; i++) {
                    email_series_data[progressListing[i]]++
                }
            })
            $.each(email_series_data, function (status, count) {
                var email_data = []
                if (!(status in statusMapping)) {
                    return true
                }
                email_data.push({
                    name: status,
                    y: Math.floor((count / campaign.results.length) * 100),
                    count: count
                })
                email_data.push({
                    name: '',
                    y: 100 - Math.floor((count / campaign.results.length) * 100)
                })
                var chart = $("#" + statusMapping[status] + "_chart").highcharts()
                chart.series[0].update({
                    data: email_data
                })
            })

            /* Update the datatable */
            resultsTable = $("#resultsTable").DataTable()
            resultsTable.rows().every(function (i, tableLoop, rowLoop) {
                var row = this.row(i)
                var rowData = row.data()
                var rid = rowData[0]
                $.each(campaign.results, function (j, result) {
                    if (result.id == rid) {
                        rowData[8] = moment(result.send_date).format('YYYY-MM-DD HH:mm:ss')
                        rowData[7] = result.reported
                        rowData[6] = result.status
                        resultsTable.row(i).data(rowData)
                        if (row.child.isShown()) {
                            $(row.node()).find("#caret").removeClass("fa-caret-right")
                            $(row.node()).find("#caret").addClass("fa-caret-down")
                            row.child(renderTimeline(row.data()))
                        }
                        return false
                    }
                })
            })
            resultsTable.draw(false)
            /* Update the map information */
            $('[data-toggle="tooltip"]').tooltip()
            $("#refresh_message").hide()
            $("#refresh_btn").show()
            // 同步刷新送达情况条（退信/送达率随轮询更新，否则一直显示首次加载数字）
            loadDeliveryInfo()
            // 同步刷新培训情况条（派训后目标查看/完成人数随轮询更新）
            loadTrainingInfo()
        })
}

function load() {
    campaign.id = window.location.pathname.split('/').slice(-1)[0]
    api.campaignId.results(campaign.id)
        .success(function (c) {
            campaign = c
            if (campaign) {
                $("title").text(c.name + " - 活动结果")
                $("#loading").hide()
                $("#campaignResults").show()
                loadDeliveryInfo()
                loadTrainingInfo()
                // Set the title
                $("#page-title").text(c.name + " 的结果")
                if (c.status == "Completed") {
                    $('#complete_button')[0].disabled = true;
                    $('#complete_button').text('已完成');
                    doPoll = false;
                }
                // Setup viewing the details of a result
                $("#resultsTable").on("click", ".timeline-event-details", function () {
                    // Show the parameters
                    payloadResults = $(this).parent().find(".timeline-event-results")
                    if (payloadResults.is(":visible")) {
                        $(this).find("i").removeClass("fa-caret-down")
                        $(this).find("i").addClass("fa-caret-right")
                        payloadResults.hide()
                    } else {
                        $(this).find("i").removeClass("fa-caret-right")
                        $(this).find("i").addClass("fa-caret-down")
                        payloadResults.show()
                    }
                })
                // Setup the results table
                resultsTable = $("#resultsTable").DataTable({
                    destroy: true,
                    
                    "order": [
                        [2, "asc"]
                    ],
                    columnDefs: [{
                            orderable: false,
                            targets: "no-sort"
                        }, {
                            className: "details-control",
                            "targets": [1]
                        }, {
                            "visible": false,
                            "targets": [0, 8]
                        },
                        {
                            "render": function (data, type, row) {
                                return createStatusLabel(data, row[8])
                            },
                            "targets": [6]
                        },
                        {
                            className: "text-center",
                            "render": function (reported, type, row) {
                                if (type == "display") {
                                    if (reported) {
                                        return "<i class='fas fa-check-circle text-center text-success'></i>"
                                    }
                                    return "<i role='button' class='fas fa-times-circle text-center text-muted' onclick='report_mail(\"" + row[0] + "\", \"" + campaign.id + "\");'></i>"
                                }
                                return reported
                            },
                            "targets": [7]
                        }
                    ]
                });
                resultsTable.clear();
                var email_series_data = {}
                var timeline_series_data = []
                Object.keys(statusMapping).forEach(function (k) {
                    email_series_data[k] = 0
                });
                $.each(campaign.results, function (i, result) {
                    resultsTable.row.add([
                        result.id,
                        "<i id=\"caret\" class=\"fas fa-caret-right\"></i>",
                        escapeHtml(result.last_name) || "",
                        escapeHtml(result.first_name) || "",
                        escapeHtml(result.email) || "",
                        escapeHtml(result.position) || "",
                        result.status,
                        result.reported,
                        result.send_date ? moment(result.send_date).format('YYYY-MM-DD HH:mm:ss') : "",
                    ])
                    email_series_data[result.status]++;
                    if (result.reported) {
                        email_series_data['Email Reported']++
                    }
                    // Backfill status values
                    var step = progressListing.indexOf(result.status)
                    for (var i = 0; i < step; i++) {
                        email_series_data[progressListing[i]]++
                    }
                })
                resultsTable.draw();
                // Setup tooltips
                $('[data-toggle="tooltip"]').tooltip()
                // Setup the individual timelines
                $('#resultsTable tbody').on('click', 'td.details-control', function () {
                    var tr = $(this).closest('tr');
                    var row = resultsTable.row(tr);
                    if (row.child.isShown()) {
                        // This row is already open - close it
                        row.child.hide();
                        tr.removeClass('shown');
                        $(this).find("i").removeClass("fa-caret-down")
                        $(this).find("i").addClass("fa-caret-right")
                    } else {
                        // Open this row
                        $(this).find("i").removeClass("fa-caret-right")
                        $(this).find("i").addClass("fa-caret-down")
                        row.child(renderTimeline(row.data())).show();
                        tr.addClass('shown');
                    }
                });
                // Setup the graphs
                $.each(campaign.timeline, function (i, event) {
                    if (event.message == "Campaign Created") {
                        return true
                    }
                    var event_date = moment.utc(event.time).local()
                    timeline_series_data.push({
                        email: event.email,
                        message: event.message,
                        x: event_date.valueOf(),
                        y: 1,
                        marker: {
                            fillColor: (statuses[event.message] || { color: "#8C8C8C" }).color
                        }
                    })
                })
                renderTimelineChart({
                    data: timeline_series_data
                })
                $.each(email_series_data, function (status, count) {
                    var email_data = []
                    if (!(status in statusMapping)) {
                        return true
                    }
                    email_data.push({
                        name: statuses[status].name || status,
                        y: Math.floor((count / campaign.results.length) * 100),
                        count: count
                    })
                    email_data.push({
                        name: '',
                        y: 100 - Math.floor((count / campaign.results.length) * 100)
                    })
                    var chart = renderPieChart({
                        elemId: statusMapping[status] + '_chart',
                        title: statuses[status].name || status,
                        name: status,
                        data: email_data,
                        colors: [statuses[status].color, '#dddddd']
                    })
                })


            }
        })
        .error(function () {
            $("#loading").hide()
            errorFlash(" 未找到该活动！")
        })
}

var setRefresh

function refresh() {
    if (!doPoll) {
        return;
    }
    // 页面处于后台标签页时跳过本轮刷新，只保留定时器，回到前台立即补一次
    if (document.visibilityState !== "visible") {
        clearTimeout(setRefresh)
        setRefresh = setTimeout(refresh, 60000)
        return;
    }
    $("#refresh_message").show()
    $("#refresh_btn").hide()
    poll()
    clearTimeout(setRefresh)
    setRefresh = setTimeout(refresh, 60000)
};

// 切回活动结果页时立即刷新一次（后台期间暂停的轮询补齐）
document.addEventListener("visibilitychange", function () {
    if (document.visibilityState === "visible" && doPoll && setRefresh) {
        refresh()
    }
});

function report_mail(rid, cid) {
    Swal.fire({
        title: "确定要操作吗？",
        text: "此结果将被标记为已举报 (RID: " + rid + ")",
        type: "question",
        animation: false,
        showCancelButton: true,
        confirmButtonText: "继续",
        cancelButtonText: "取消",
        confirmButtonColor: BrandTheme.primary,
        reverseButtons: true,
        allowOutsideClick: false,
        showLoaderOnConfirm: true
    }).then(function (result) {
        if (result.value){
            api.campaignId.get(cid).success((function(c) {
                report_url = new URL(c.url)
                report_url.pathname = '/report'
                report_url.search = "?rid=" + rid
                fetch(report_url)
                .then(response => {
                    if (!response.ok) {
                        throw new Error(`HTTP错误！状态码: ${response.status}`);
                    }
                    refresh();
                })
                .catch(error => {
                    let errorMessage = error.message;
                    if (error.message === "Failed to fetch") {
                        errorMessage = "可能是混合内容问题或网络连接异常。";
                    }
                    Swal.fire({
                        title: '错误',
                        text: errorMessage,
                        type: 'error',
                        confirmButtonText: '关闭'
                    });
                });
            }));
        }
    })
}

// Export campaign report as HTML (open in new tab for print/PDF)
function exportReport() {
    if (!campaign || !campaign.id) {
        errorFlash('请先加载活动数据')
        return
    }
    window.open('/api/campaigns/' + campaign.id + '/report', '_blank')
}

// 送达情况条：已发送/退信/送达率 + IMAP 未配置提醒
// 培训情况统计：中招（点击/提交）与派训/查看/完成人数，从已加载的结果与时间线计算
function loadTrainingInfo() {
    if (!campaign || !campaign.id) return
    var victims = {}
    $.each(campaign.results || [], function (i, r) {
        if (r.status === 'Clicked Link' || r.status === 'Submitted Data') {
            victims[r.email] = true
        }
    })
    var sent = {}, viewed = {}, done = {}
    $.each(campaign.timeline || [], function (i, e) {
        if (!e.email) return
        if (e.message === 'Training Sent') sent[e.email] = true
        if (e.message === 'Training Viewed') viewed[e.email] = true
        if (e.message === 'Training Completed') done[e.email] = true
    })
    if (Object.keys(victims).length === 0 && Object.keys(sent).length === 0) return
    $("#trg-victims").text(Object.keys(victims).length)
    $("#trg-sent").text(Object.keys(sent).length)
    $("#trg-viewed").text(Object.keys(viewed).length)
    $("#trg-done").text(Object.keys(done).length)
    $("#trainingPanel").show()
}

// 向中招人员派发安全培训：人工确认闸门（对外发信动作）→ 选择培训内容 → 发送
function sendTraining() {
    if (!campaign || !campaign.id) {
        errorFlash('请先加载活动数据')
        return
    }
    var victims = (campaign.results || []).filter(function (r) {
        return r.status === 'Clicked Link' || r.status === 'Submitted Data'
    })
    var submitted = victims.filter(function (r) { return r.status === 'Submitted Data' }).length
    if (!victims.length) {
        Swal.fire({
            title: '没有中招人员',
            text: '当前活动没有"已点击"或"已提交"记录，无需派发培训',
            type: 'info',
            confirmButtonText: '知道了'
        })
        return
    }
    $.ajax({ url: '/api/training_pages/', dataType: 'json', headers: { "Authorization": "Bearer " + user.api_key } }).done(function (tps) {
        var options = { '0': '自动（活动钓鱼页挂接的培训页，无则内置兜底页）' }
        $.each(tps || [], function (i, t) {
            options[String(t.id)] = t.name
        })
        Swal.fire({
            title: '向中招人员派发安全培训',
            html: '将向 <b>' + victims.length + '</b> 名中招人员（点击 ' + (victims.length - submitted) +
                ' 人 / 提交凭据 ' + submitted + ' 人）发送培训提醒邮件。<br>' +
                '<span style="font-size:12px;color:var(--text-muted);">这是对外发信动作，请确认已获得演练授权；已派发过的人员会自动跳过。</span>',
            type: 'warning',
            input: 'select',
            inputOptions: options,
            inputPlaceholder: '选择培训内容',
            showCancelButton: true,
            confirmButtonText: '确认派发',
            cancelButtonText: '取消',
            confirmButtonColor: BrandTheme.primary,
            reverseButtons: true,
            allowOutsideClick: false,
            showLoaderOnConfirm: true,
            preConfirm: function (val) {
                return new Promise(function (resolve, reject) {
                    $.ajax({
                        url: '/api/campaigns/' + campaign.id + '/training/send',
                        method: 'POST',
                        contentType: 'application/json',
                        headers: { "Authorization": "Bearer " + user.api_key },
                        data: JSON.stringify({ training_page_id: parseInt(val, 10) || 0 })
                    }).done(function (resp) {
                        resolve(resp)
                    }).fail(function (xhr) {
                        reject((xhr.responseJSON && xhr.responseJSON.message) || '派发失败')
                    })
                })
            }
        }).then(function (r) {
            if (r.dismiss) return
            var resp = r.value || {}
            if (!resp.success) {
                Swal.fire({ title: '派发失败', text: resp.message || '未知错误', type: 'error', confirmButtonText: '知道了' })
                return
            }
            var d = resp.data || {}
            var html = '已向 <b>' + d.sent + '</b> 名中招人员发送培训邮件'
            if (d.failed > 0) {
                html += '，<span style="color:#E53935;">失败 ' + d.failed + ' 封</span>：' +
                    (d.failures || []).map(escapeHtml).join('；')
            }
            html += '<br><span style="font-size:12px;color:var(--text-muted);">培训内容：' + escapeHtml(d.training_page || '自动') + '</span>'
            Swal.fire({ title: '派发完成', html: html, type: 'success', confirmButtonText: '好的' })
            refresh()
        })
    }).fail(function () {
        errorFlash('无法获取培训页面列表，请检查登录状态')
    })
}

function loadDeliveryInfo() {    if (!campaign || !campaign.id) return
    api.campaignId.summary(campaign.id)
        .success(function (s) {
            var st = s.stats || {}
            var sent = st.sent || 0
            var bounced = st.bounced || 0
            var errored = st.error || 0
            if (sent <= 0) return // 草稿/未发送活动不展示
            $("#dlv-sent").text(sent)
            $("#dlv-bounced").text(bounced)
            $("#dlv-error").text(errored)
            var rate = Math.max(0, (sent - bounced) / sent * 100)
            $("#dlv-rate").text(rate.toFixed(1) + '%')
            var rateEl = $("#dlv-rate")
            rateEl.css('color', rate >= 95 ? '#4CAF50' : (rate >= 80 ? '#FFB300' : '#E53935'))
            $("#deliveryPanel").show()
        })
    api.IMAP.enabled()
        .success(function (r) {
            if (r && r.data === false) {
                $("#imapWarnBanner").show()
            }
        })
}

// AI Analyze Campaign
function aiAnalyzeCampaign() {
    if (!campaign || !campaign.id) {
        errorFlash('请先加载活动数据')
        return
    }

    var btn = event.target.closest('button')
    btn.disabled = true
    btn.innerHTML = '<i class="fas fa-spinner fa-spin"></i> 分析中...'

    api.ai.analyze_campaign({campaign_id: campaign.id})
        .success(function(resp) {
            var r = resp.data
            var html = '<div class="ai-report">'
            html += '<div class="ai-report-summary"><h4>执行摘要</h4><p>' + (r.executive_summary || '') + '</p></div>'

            if (r.stats_analysis) {
                html += '<div class="ai-report-stats"><h4>数据指标</h4>'
                html += '<p>打开率: ' + r.stats_analysis.open_rate + ' | 点击率: ' + r.stats_analysis.click_rate + ' | 提交率: ' + r.stats_analysis.submit_rate + '</p>'
                html += '<p>评估: ' + r.stats_analysis.assessment + '</p></div>'
            }

            if (r.key_findings && r.key_findings.length) {
                html += '<div><h4>关键发现</h4><ul>'
                $.each(r.key_findings, function(i, f) { html += '<li>' + f + '</li>' })
                html += '</ul></div>'
            }

            if (r.risk_indicators && r.risk_indicators.length) {
                html += '<div><h4 style="color:#E53935">风险指标</h4><ul>'
                $.each(r.risk_indicators, function(i, f) { html += '<li>' + f + '</li>' })
                html += '</ul></div>'
            }

            if (r.recommendations && r.recommendations.length) {
                html += '<div><h4 style="color:' + BrandTheme.primary + '">改进建议</h4><ul>'
                $.each(r.recommendations, function(i, f) { html += '<li>' + f + '</li>' })
                html += '</ul></div>'
            }

            html += '</div>'

            $('#aiReportContent').html(html)
            $('#aiReportPanel').show()
            successFlash('AI 分析完成')
        })
        .error(function(data) {
            errorFlash(data.responseJSON ? data.responseJSON.message : 'AI 分析失败')
        })
        .always(function() {
            btn.disabled = false
            btn.innerHTML = '<i class="fas fa-magic"></i> AI 智能分析'
        })
}

$(document).ready(function () {
    Highcharts.setOptions({
        global: {
            useUTC: false
        }
    })
    // 复测对比：与同批目标上一场演练对比（改善率证明培训成效）
    $('#retestBtn').on('click', function () {
        $.ajax({
            url: '/api/campaigns/' + campaign.id + '/retest-compare',
            headers: { 'Authorization': 'Bearer ' + user.api_key }
        }).done(function (resp) {
            if (!resp || !resp.success) {
                Swal.fire('无法对比', (resp && resp.message) || '未找到可对比的上一场演练', 'info');
                return;
            }
            var d = resp.data;
            var rate = Math.round(d.improve_rate);
            Swal.fire({
                title: '复测对比',
                html: '<div style="text-align:left;font-size:13.5px;line-height:2;">' +
                    '基线：<b>' + escapeHtml(d.prev_name) + '</b>（' + d.prev_date + '）<br>' +
                    '本场：<b>' + escapeHtml(d.base_name) + '</b>（' + d.base_date + '）<br>' +
                    '两场共同覆盖：<b>' + d.overlap + '</b> 人<hr style="margin:8px 0">' +
                    '上次中招本次未中（<b style="color:#52C41A">改善</b>）：<b>' + d.improved + '</b> 人<br>' +
                    '两次都中招（<b style="color:#E53935">顽固</b>）：<b>' + d.both_hit + '</b> 人<br>' +
                    '上次未中本次中招（<b style="color:#FFB300">复发</b>）：<b>' + d.regressed + '</b> 人<hr style="margin:8px 0">' +
                    '<span style="font-size:18px;font-weight:700;color:' + (rate >= 30 ? '#52C41A' : '#FFB300') + '">' + rate + '%</span> 上次中招者经培训后本次躲开的比例</div>',
                confirmButtonText: '知道了',
                confirmButtonColor: BrandTheme.primary
            });
        });
    });

    load();

    // Start the polling loop
    setRefresh = setTimeout(refresh, 60000)
})
