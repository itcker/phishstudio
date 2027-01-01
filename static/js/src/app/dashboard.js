var campaigns = []
var statuses = {
    "Email Sent": { color: "#4CAF50", label: "label-success", icon: "fa-envelope", name: "已发送" },
    "Emails Sent": { color: "#4CAF50", label: "label-success", icon: "fa-envelope", name: "已发送" },
    "Created": { label: "label-default", name: "草稿" },
    "In progress": { label: "label-primary", name: "进行中" },
    "Queued": { label: "label-info", name: "队列中" },
    "Completed": { label: "label-success", name: "已完成" },
    "Email Opened": { color: "#FFB300", label: "label-warning", icon: "fa-envelope", name: "已打开" },
    "Email Reported": { color: "#06B6D4", label: "label-warning", icon: "fa-bullhorn", name: "已报告" },
    "Clicked Link": { color: "#FA541C", label: "label-clicked", icon: "fa-mouse-pointer", name: "已点击" },
    "Success": { color: "#E53935", label: "label-danger", icon: "fa-exclamation", name: "成功" },
    "Error": { color: "#8C8C8C", label: "label-default", icon: "fa-times", name: "错误" },
    "Error Sending Email": { color: "#8C8C8C", label: "label-default", icon: "fa-times", name: "发送失败" },
    "Submitted Data": { color: "#E53935", label: "label-danger", icon: "fa-exclamation", name: "已提交" },
    "Unknown": { color: "#8C8C8C", label: "label-default", icon: "fa-question", name: "未知" },
    "Attachment Opened": { color: "#8B5CF6", label: "label-purple", icon: "fa-paperclip", name: "已下载附件" },
    "Sending": { color: "#FA541C", label: "label-primary", icon: "fa-spinner", name: "发送中" },
    "Campaign Created": { label: "label-success", icon: "fa-rocket", name: "活动已创建" }
}

var statsMapping = {
    "sent": "Email Sent",
    "opened": "Email Opened",
    "email_reported": "Email Reported",
    "clicked": "Clicked Link",
    "submitted_data": "Submitted Data",
}

function deleteCampaign(idx) {
    Swal.fire({
        title: "确认删除？",
        text: "此操作将删除活动 " + campaigns[idx].name + "，且无法撤销！",
        type: "warning",
        animation: false,
        showCancelButton: true,
        cancelButtonText: "取消",
        confirmButtonText: "删除",
        confirmButtonColor: "#E53935",
        reverseButtons: true,
        allowOutsideClick: false,
        showLoaderOnConfirm: true,
        preConfirm: function () {
            return new Promise(function (resolve, reject) {
                api.campaignId.delete(campaigns[idx].id)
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
                location.reload()
            });
        }
    })
}

/* 数字滚动动画 */
function animateCounter(el, target) {
    if (!el) return;
    var current = 0;
    var duration = 800;
    var step = Math.max(1, Math.ceil(target / (duration / 16)));
    var timer = setInterval(function() {
        current += step;
        if (current >= target) {
            current = target;
            clearInterval(timer);
        }
        el.textContent = current.toLocaleString();
    }, 16);
}

/* ========== 中招终端 / 浏览器占比环形图（双维度，同一数据源） ========== */
var termChart = null, browserChart = null;
var overviewChart = null, credChart = null;
// 类别色板（固定色，与攻击链状态色一样不跟随主题，保证统计语义稳定）
var TERM_COLORS = ["#1890FF", "#00BCD4", "#52C41A", "#FFB300", "#FA541C", "#9333EA", "#EB2F96", "#8C8C8C"];

// 把 OS×浏览器 聚合项按单一维度（os/browser）归并计数，按量降序
function collapseTermItems(items, dim) {
    var agg = {};
    $.each(items, function (i, it) {
        var k = it[dim] || "未知";
        agg[k] = (agg[k] || 0) + (it.count || 0);
    });
    var arr = [];
    $.each(agg, function (k, v) { arr.push({ name: k, y: v }); });
    arr.sort(function (a, b) { return b.y - a.y; });
    return arr;
}

// 超过 n 类时把尾部合并为「其他」
function mergeTermTopN(data, n) {
    n = n || 7;
    var top = data.slice(0, n), rest = data.slice(n);
    if (rest.length) {
        var rc = 0;
        $.each(rest, function (i, it) { rc += it.y; });
        top.push({ name: "其他", y: rc });
    }
    return top;
}

// 占比环图：空心中心 + 白色扇区间隔 + 引导线标签（名称+百分比）+ 底部图例
function drawTermDonut(chart, elId, data, emptyHint) {
    if (chart) { chart.destroy(); chart = null; }
    var el = document.getElementById(elId);
    if (!el) return null;
    if (!data.length) {
        el.innerHTML = '<div class="chart-empty-hint">' + emptyHint + '</div>';
        return null;
    }
    // Highcharts 不识别 CSS 变量：图例文字与扇区间隔色都要现取计算值
    var legendColor = getComputedStyle(document.documentElement).getPropertyValue("--text-secondary").trim() || "#595959";
    var panel = el.closest ? el.closest(".sa-panel") : null;
    var gapColor = panel ? getComputedStyle(panel).backgroundColor : "#FFFFFF";
    return Highcharts.chart(elId, {
        chart: { type: "pie", backgroundColor: "transparent", spacing: [4, 8, 4, 8] },
        title: { text: null },
        plotOptions: {
            pie: {
                innerSize: "60%",
                borderWidth: 2,
                borderColor: gapColor,
                allowPointSelect: true,
                cursor: "pointer",
                showInLegend: true,
                colors: TERM_COLORS,
                dataLabels: {
                    enabled: true,
                    distance: 12,
                    softConnector: true,
                    formatter: function () {
                        return this.point.name + " " + Math.round(this.percentage || 0) + "%";
                    },
                    style: { fontSize: "11px", color: legendColor, fontWeight: "400" }
                }
            }
        },
        tooltip: {
            useHTML: false,
            formatter: function () {
                var pct = Math.round(this.point.percentage || 0);
                return "<b>" + this.point.name + "</b><br>中招 " + this.y + " 人（" + pct + "%）";
            }
        },
        legend: {
            align: "right", verticalAlign: "middle", layout: "vertical",
            itemStyle: { fontSize: "11px", color: legendColor, fontWeight: "400" },
            itemHoverStyle: { color: legendColor }
        },
        series: [{ name: "中招终端", data: data }],
        credits: { enabled: false }
    });
}

// 壳/国产浏览器清单（脚注统计用，与后端 parseBrowserFamily 国产优先口径同源）
var SHELL_BROWSERS = ["微信内置", "QQ 浏览器", "华为浏览器", "OPPO 浏览器", "vivo 浏览器", "小米浏览器", "夸克", "UC 浏览器", "百度浏览器", "搜狗浏览器", "360 安全", "360 极速", "三星浏览器"];

function renderTerminalChart(stats) {
    stats = stats || {};
    var items = stats.items || [];
    $("#term-total").text((stats.total || 0).toLocaleString());
    $("#term-bots").text((stats.bots_excluded || 0).toLocaleString());
    var submitted = 0;
    $.each(items, function (i, it) { submitted += it.submitted || 0; });
    $("#term-submitted").text(submitted.toLocaleString());

    // 系统维度 / 浏览器维度各一张环图
    termChart = drawTermDonut(termChart, "terminal_chart", mergeTermTopN(collapseTermItems(items, "os")), "暂无中招终端数据");
    browserChart = drawTermDonut(browserChart, "browser_chart", mergeTermTopN(collapseTermItems(items, "browser")), "暂无中招浏览器数据");

    // 浏览器面板脚注：覆盖类别数 / 壳浏览器人数 / 未识别人数
    var kinds = 0, unknown = 0, shell = 0;
    $.each(items, function (i, it) {
        if (it.browser === "未知浏览器") { unknown += it.count || 0; return; }
        kinds++;
        if (SHELL_BROWSERS.indexOf(it.browser) >= 0) shell += it.count || 0;
    });
    $("#br-kinds").text(kinds);
    $("#br-shell").text(shell.toLocaleString());
    $("#br-unknown").text(unknown.toLocaleString());
}

function fetchVictimTerminals() {
    if (document.visibilityState !== "visible") return;
    $.ajax({
        url: "/api/dashboard/victim-terminals", method: "GET",
        headers: { "Authorization": "Bearer " + user.api_key }
    }).done(function (resp) {
        if (!resp || !resp.success) return;
        renderTerminalChart(resp.data || {});
    });
}

/* ========== 演练趋势 tab：成功率趋势 / 凭据分析 ========== */
// 凭据分析面板只展示聚合数字（强度分布 / 弱口令占比），不含任何密码明文；
// 完整明细在「凭据报表」页（仅管理员）。
var credStatsLoaded = false;

var credFeedTimer = null;
var credFeedRotate = null;
function fetchCredentialFeed() {
    $.ajax({
        url: "/api/dashboard/credential-feed", method: "GET",
        headers: { "Authorization": "Bearer " + user.api_key }
    }).done(function (resp) {
        if (!resp || !resp.success) return;
        renderCredFeed(resp.data || []);
    });
}
function renderCredFeed(items) {
    var el = $("#cred_feed");
    if (!el.length) return;
    if (!items.length) {
        el.html('<div style="text-align:center;color:var(--text-muted);font-size:12px;padding-top:40px;">暂无凭据捕获记录</div>');
        return;
    }
    var colorOf = ["#E53935", "#FFB300", "#00BCD4", "#52C41A"];
    var textOf = ["弱", "一般", "良好", "强"];
    var renderAll = function () {
        var html = "";
        // 只渲染容器装得下的完整条数（约 3 条），杜绝露出一截的半条
        var visible = Math.max(3, Math.floor(el.height() / 52) || 3);
        $.each(items.slice(0, visible), function (i, it) {
            var t = (it.time || "").replace("T", " ").substring(5, 16);
            html += '<div class="cred-feed-item" style="--feed-color:' + colorOf[it.strength] + ';">' +
                '<div class="cfi-row1">' +
                '<span class="cfi-badge">' + textOf[it.strength] + '</span>' +
                '<span class="cfi-mail">' + escapeHtml(it.email_masked) + '</span>' +
                '<span class="cfi-time">' + t + '</span>' +
                '</div>' +
                '<div class="cfi-camp" title="' + escapeHtml(it.campaign_name) + '">' + escapeHtml(it.campaign_name) + '</div>' +
                '</div>';
        });
        el.html(html);
    };
    renderAll();
    // 滚动轮播：每 3.5s 把队尾一条移到队首重渲（淡入动画）
    if (credFeedRotate) clearInterval(credFeedRotate);
    credFeedRotate = setInterval(function () {
        if (document.visibilityState !== "visible") return;
        items.unshift(items.pop());
        renderAll();
    }, 3500);
}

function fetchCredentialStats() {
    $.ajax({
        url: "/api/credentials/stats", method: "GET",
        headers: { "Authorization": "Bearer " + user.api_key }
    }).done(function (resp) {
        if (!resp || !resp.success) return;
        renderCredentialPanel(resp.data || {});
        credStatsLoaded = true;
        fetchCredentialFeed();
    });
}

function renderCredentialPanel(stats) {
    $("#cred-weak-pct").text((stats.weak_percent || 0).toFixed(1) + "%");
    $("#cred-total").text((stats.total || 0).toLocaleString());
    $("#cred-reuse").text(stats.reused_groups || 0);

    // 强度四档固定语义色：统计含义不随品牌主题变化
    // 图例文字色：Highcharts 不识别 CSS 变量，取计算值
    var legendColor = getComputedStyle(document.documentElement).getPropertyValue("--text-secondary").trim() || "#595959";
    var colorOf = { weak: "#E53935", fair: "#FFB300", good: "#00BCD4", strong: "#52C41A" };
    var labelOf = { weak: "弱", fair: "一般", good: "良好", strong: "强" };
    var data = [];
    $.each(stats.strength_dist || [], function (i, d) {
        data.push({ name: labelOf[d.key] || d.key, y: d.count, color: colorOf[d.key] });
    });
    if (!data.length) data = [{ name: "暂无数据", y: 1, color: "#cccccc" }];

    // Highcharts 不识别 CSS 变量：扇区间隔色取面板实色
    var panelColor = getComputedStyle(document.getElementById("cred_panel")).getPropertyValue("--panel-bg") || "#ffffff";
    // 先销毁旧实例：stats 重复拉取时避免双图叠加（图例被挤掉、标签双份的根因）
    if (credChart) { credChart.destroy(); credChart = null; }
    credChart = Highcharts.chart("cred_chart", {
        chart: { type: "pie", backgroundColor: "transparent", spacing: [2, 2, 2, 2] },
        title: { text: null },
        plotOptions: {
            // center 显式居中 + size 撑满高度：消除宽容器下环图偏移与四周留空
            // 数据标签画在扇区内部（白字）：大档位显示「名称 百分比」，小占比自动简化避免拥挤
            pie: {
                innerSize: "58%", borderWidth: 2, borderColor: panelColor, showInLegend: true,
                center: ["42%", "50%"], size: "96%",
                dataLabels: { enabled: false }
            }
        },
        tooltip: { pointFormat: "{point.name}：<b>{point.y}</b> 条（{point.percentage:.1f}%）" },
        // 图例左侧竖排（文字在环左边），x 偏移收紧与环的间距
        legend: {
            align: "left", verticalAlign: "middle", layout: "vertical",
            itemMarginTop: 7, x: 4, itemStyle: { fontSize: "11.5px", color: legendColor }
        },
        series: [{ name: "密码强度", data: data }],
        credits: { enabled: false }
    });
}

function bindTrendTabs() {
    // 默认凭据分析时（管理员），初始即加载聚合数据
    if ($("#tabCred").hasClass("active") && !credStatsLoaded) {
        fetchCredentialStats();
    }
    $("#tabTrend, #tabCred").on("click", function () {
        var isCred = this.id === "tabCred";
        $("#tabTrend, #tabCred").removeClass("active");
        $(this).addClass("active");
        var hasCred = $("#cred_panel").length > 0;
        $("#overview_chart").css("display", (isCred && hasCred) ? "none" : "block");
        if (hasCred) $("#cred_panel").css("display", isCred ? "flex" : "none");
        // 入场动画：先移除再强制回流，保证每次切换都能重播
        var $shown = (isCred && hasCred) ? $("#cred_panel") : $("#overview_chart");
        $shown.removeClass("anim-in");
        if ($shown.length) { void $shown[0].offsetWidth; $shown.addClass("anim-in"); }
        $("#trendSub").text(isCred ? "捕获凭据的强度分布与风险概况" : "各活动点击成功率走势");
        if (!isCred && overviewChart) setTimeout(function () { overviewChart.reflow(); }, 60);
        if (isCred) {
            if (!credStatsLoaded) fetchCredentialStats();
            else if (credChart) setTimeout(function () { credChart.reflow(); }, 60);
        }
        // 真人点击 → 暂停轮播 30 秒
        if (e && e.originalEvent) {
            stopTrendRotate();
            clearTimeout(window._trendResume);
            window._trendResume = setTimeout(startTrendRotate, 30000);
        }
    });
    startTrendRotate();
}

/* 演练趋势自动轮播：凭据分析 ↔ 成功率趋势 */
var trendRotateTimer = null;
function startTrendRotate() {
    if (trendRotateTimer || !$("#tabCred").length) return;   // 非管理员无凭据 tab，不轮播
    trendRotateTimer = setInterval(function () {
        if (document.hidden) return;
        var next = $("#tabCred").hasClass("active") ? "#tabTrend" : "#tabCred";
        $(next).trigger("click");
    }, 9000);
}
function stopTrendRotate() {
    if (trendRotateTimer) { clearInterval(trendRotateTimer); trendRotateTimer = null; }
}

/* 终端分析 tab：系统占比 / 浏览器占比切换。
   双图层方案：两层都按容器真实宽度渲染（隐藏层 opacity:0），
   切换只动透明度，图表宽度始终正确，无需 reflow。 */
function bindSideTabs() {
    // 窗口拉伸时环图自适应双保险：Highcharts 自带 reflow 依赖其内部监听，
    // 侧栏布局（absolute 图层）场景下显式补一次，确保任何拉伸都跟随
    var reflowTimer = null;
    $(window).on("resize", function () {
        clearTimeout(reflowTimer);
        reflowTimer = setTimeout(function () {
            if (termChart) termChart.reflow();
            if (browserChart) browserChart.reflow();
            if (credChart) credChart.reflow();
            if (overviewChart) overviewChart.reflow();
        }, 200);
    });
    $("#tabTerm, #tabBr").on("click", function (e) {
        var isBr = this.id === "tabBr";
        $("#tabTerm, #tabBr").removeClass("active");
        $(this).addClass("active");
        $("#term_wrap").toggleClass("off", isBr);
        $("#br_wrap").toggleClass("off", !isBr);
        if (e && e.originalEvent) {
            stopSideRotate();
            clearTimeout(window._sideResume);
            window._sideResume = setTimeout(startSideRotate, 30000);
        }
    });
    startSideRotate();
}

/* 终端分析自动轮播：系统占比 ↔ 浏览器占比 */
var sideRotateTimer = null;
function startSideRotate() {
    if (sideRotateTimer) return;
    sideRotateTimer = setInterval(function () {
        if (document.hidden) return;
        var next = $("#tabTerm").hasClass("active") ? "#tabBr" : "#tabTerm";
        $(next).trigger("click");
    }, 9000);
}
function stopSideRotate() {
    if (sideRotateTimer) { clearInterval(sideRotateTimer); sideRotateTimer = null; }
}

/* ========== 系统状态轮询 ========== */
function sysLevelColor(pct, warn, crit) {
    if (pct >= crit) return "#E53935";
    if (pct >= warn) return "#FFB300";
    return BrandTheme.primary;
}

// 紧凑横条渲染：细进度条 + 百分比（沿用 setRing 名称与阈值逻辑，环图改横条）
function setRing(ringId, valueId, pct, warn, crit) {
    var fillEl = document.getElementById(ringId);
    var valueEl = document.getElementById(valueId);
    if (!fillEl || !valueEl) return;
    var color = sysLevelColor(pct, warn, crit);
    fillEl.style.width = Math.min(100, pct) + "%";
    fillEl.style.background = color;
    valueEl.textContent = Math.round(pct) + "%";
    valueEl.style.color = "var(--text-primary)";
    if (pct >= crit) valueEl.style.color = "#E53935";
    else if (pct >= warn) valueEl.style.color = "#FFB300";
}

function fmtBytes(bytes) {
    if (!bytes && bytes !== 0) return "--";
    var gb = bytes / 1024 / 1024 / 1024;
    if (gb >= 1) return gb.toFixed(1) + " GB";
    return Math.round(bytes / 1024 / 1024) + " MB";
}

function fmtUptime(sec) {
    if (!sec || sec < 0) return "--";
    var d = Math.floor(sec / 86400);
    var h = Math.floor((sec % 86400) / 3600);
    var m = Math.floor((sec % 3600) / 60);
    if (d > 0) return d + " 天 " + h + " 小时";
    if (h > 0) return h + " 小时 " + m + " 分";
    return m + " 分钟";
}

function fetchSystemStats() {
    if (document.visibilityState !== "visible") return;
    $.ajax({
        url: "/api/system/stats", method: "GET",
        headers: { "Authorization": "Bearer " + user.api_key }
    }).done(function (resp) {
        if (!resp || !resp.success) return;
        var d = resp.data;
        setRing("ring-cpu", "sys-cpu-value", d.cpu_percent || 0, 80, 90);
        $("#sys-cpu-sub").html("已运行 " + fmtUptime(d.proc && d.proc.uptime_sec) + " · 进程 " +
            (d.proc ? d.proc.heap_mb : "--") + " MB · 协程 " + (d.proc ? d.proc.goroutines : "--"));
        if (d.mem) {
            setRing("ring-mem", "sys-mem-value", d.mem.percent, 80, 90);
            $("#sys-mem-sub").text("已用 " + fmtBytes(d.mem.used) + " / 共 " + fmtBytes(d.mem.total));
        }
        if (d.disk) {
            setRing("ring-disk", "sys-disk-value", d.disk.percent, 80, 90);
            $("#sys-disk-sub").text("已用 " + fmtBytes(d.disk.used) + " / 共 " + fmtBytes(d.disk.total));
        }
    });
}

/* ========== 最新动态（系统日志 + 活动事件聚合） ========== */
var tlLevelColors = {
    info: BrandTheme.primary,
    warn: "#FFB300",
    warning: "#FFB300",
    error: "#E53935",
    fatal: "#E53935",
    danger: "#E53935",
    "event-clicked": "#FA541C",
    "event-reported": "#06B6D4"
};

var activityUpTimer = null, activityIdx = 0;

// 活动时间格式化：数据库事件时间为 UTC（带时区后缀）需转本地；
// 进程内日志时间戳已是本地时间（无后缀）直接截取，避免二次偏移
function fmtActTime(s) {
    if (!s) return "";
    s = String(s);
    if (/[zZ]$|[+-]\d{2}:?\d{2}$/.test(s)) {
        return moment.utc(s.replace(" ", "T")).local().format("MM-DD HH:mm");
    }
    return s.replace("T", " ").substring(5, 16);
}

function fetchActivity() {
    if (document.visibilityState !== "visible") return;
    $.ajax({
        url: "/api/dashboard/activity", method: "GET",
        headers: { "Authorization": "Bearer " + user.api_key }
    }).done(function (resp) {
        if (!resp || !resp.success) return;
        var items = (resp.data || []).slice(0, 12);
        var parts = [];
        $.each(items, function (i, e) {
            parts.push("[" + fmtActTime(e.time) + "] " + escapeHtml(e.message));
        });
        var txt = parts.length ? parts.join("　·　") : "暂无系统动态";
        var $tr = $("#activity-scroll");
        if (!$tr.length) return;
        $tr.text(txt + "　·　");
        // 速度约 65px/秒：短内容不低于 20 秒，长内容不至于几分钟才滚完
        var w = $tr[0].scrollWidth || txt.length * 13;
        var dur = Math.max(20, Math.round(w / 65));
        $tr.css({ "animation-name": "sa-marquee", "animation-duration": dur + "s" });
    });
}

/* 渲染趋势图 */
function generateTimelineChart(campaigns) {
    var overview_data = []
    $.each(campaigns, function (i, campaign) {
        var campaign_date = moment.utc(campaign.created_date).local()
        campaign.y = 0
        campaign.y += campaign.stats.clicked
        campaign.y = Math.floor((campaign.y / campaign.stats.total) * 100)
        overview_data.push({
            campaign_id: campaign.id,
            name: campaign.name,
            x: campaign_date.valueOf(),
            y: campaign.y
        })
    })
    overviewChart = Highcharts.chart('overview_chart', {
        chart: {
            zoomType: 'x',
            type: 'areaspline',
            backgroundColor: 'transparent',
            style: { fontFamily: 'var(--font-family-base)' }
        },
        title: { text: null },
        xAxis: {
            type: 'datetime',
            lineColor: 'var(--border-color)',
            tickColor: 'var(--border-color)',
            labels: { style: { color: 'var(--text-muted)', fontSize: '11px' } },
            dateTimeLabelFormats: {
                second: '%H:%M:%S', minute: '%H:%M', hour: '%H:%M',
                day: '%m-%d', week: '%m-%d', month: '%Y-%m'
            }
        },
        yAxis: {
            min: 0, max: 100,
            gridLineColor: 'var(--border-light)',
            labels: { style: { color: 'var(--text-muted)', fontSize: '11px' }, format: '{value}%' },
            title: { text: null }
        },
        tooltip: {
            // Highcharts 不识别 CSS 变量：tooltip 配色现取计算值（暗色主题下否则透明）
            backgroundColor: getComputedStyle(document.documentElement).getPropertyValue("--bg-tertiary").trim() || "#ffffff",
            borderColor: getComputedStyle(document.documentElement).getPropertyValue("--border-color").trim() || "#dddddd",
            style: { color: getComputedStyle(document.documentElement).getPropertyValue("--text-primary").trim() || "#333333" },
            formatter: function () {
                return Highcharts.dateFormat('%Y-%m-%d %H:%M', new Date(this.x)) +
                    '<br><b>' + this.point.name + '</b><br>成功率: <b>' + this.y + '%</b>'
            }
        },
        legend: { enabled: false },
        plotOptions: {
            series: {
                marker: {
                    enabled: true, symbol: 'circle', radius: 4,
                    fillColor: BrandTheme.primary, lineWidth: 2, lineColor: '#fff'
                },
                cursor: 'pointer',
                lineWidth: 2.5,
                point: {
                    events: {
                        click: function (e) {
                            window.location.href = "/campaigns/" + this.campaign_id
                        }
                    }
                }
            }
        },
        credits: { enabled: false },
        series: [{
            data: overview_data,
            lineColor: BrandTheme.primary,
            fillColor: {
                linearGradient: { x1: 0, y1: 0, x2: 0, y2: 1 },
                stops: [[0, 'rgba(' + BrandTheme.rgb + ',0.25)'], [1, 'rgba(' + BrandTheme.rgb + ',0.02)']]
            }
        }]
    })
}

$(document).ready(function () {
    Highcharts.setOptions({ global: { useUTC: false } })

    // 系统状态与系统动态：与活动数据无关，始终加载并轮询
    fetchSystemStats()
    fetchActivity()
    setInterval(fetchSystemStats, 10000)
    setInterval(fetchActivity, 30000)
    // 中招终端分布：变化低频，60 秒刷新即可
    fetchVictimTerminals()
    setInterval(fetchVictimTerminals, 60000)
    // 演练趋势 tab（凭据分析 / 成功率趋势）与中招终端分析 tab（系统/浏览器）
    bindTrendTabs()
    bindSideTabs()
    // 凭据捕获流：进入凭据分析 tab 时已启动；此处兜底定时刷新
    if (!credFeedTimer) {
        credFeedTimer = setInterval(function () {
            if (credStatsLoaded && document.visibilityState === "visible") fetchCredentialFeed();
        }, 60000);
    }
    document.addEventListener("visibilitychange", function () {
        if (!document.hidden) {
            fetchSystemStats()
            fetchActivity()
            fetchVictimTerminals()
        }
    })

    api.campaigns.summary()
        .success(function (data) {
            $("#loading").hide()
            campaigns = data.campaigns
            if (campaigns.length > 0) {
                $("#dashboard").show()
                campaignTable = $("#campaignTable").DataTable({
                    columnDefs: [
                        { orderable: false, targets: "no-sort" },
                        { className: "color-sent", targets: [2] },
                        { className: "color-opened", targets: [3] },
                        { className: "color-clicked", targets: [4] },
                        { className: "color-success", targets: [5] },
                        { className: "color-reported", targets: [6] }
                    ],
                    order: [[1, "desc"]]
                });
                campaignRows = []
                var totalTargets = 0, totalSent = 0, totalOpened = 0;
                var totalClicked = 0, totalSubmitted = 0, totalReported = 0;
                $.each(campaigns, function (i, campaign) {
                    totalTargets += campaign.stats.total;
                    totalSent += campaign.stats.sent;
                    totalOpened += campaign.stats.opened;
                    totalClicked += campaign.stats.clicked;
                    totalSubmitted += campaign.stats.submitted_data;
                    totalReported += campaign.stats.email_reported;
                    var campaign_date = moment(campaign.created_date).format('YYYY-MM-DD HH:mm:ss')
                    var label = statuses[campaign.status].label || "label-default";
                    var statusName = statuses[campaign.status].name || campaign.status;
                    var launchDate;
                    if (moment(campaign.launch_date).isAfter(moment())) {
                        launchDate = "计划启动: " + moment(campaign.launch_date).format('YYYY-MM-DD HH:mm:ss')
                        var quickStats = launchDate + "<br><br>" + "收件人数量: " + campaign.stats.total
                    } else {
                        launchDate = "启动时间: " + moment(campaign.launch_date).format('YYYY-MM-DD HH:mm:ss')
                        var quickStats = launchDate + "<br><br>" + "收件人数量: " + campaign.stats.total + "<br><br>" + "已打开: " + campaign.stats.opened + "<br><br>" + "已点击: " + campaign.stats.clicked + "<br><br>" + "已提交凭据: " + campaign.stats.submitted_data + "<br><br>" + "错误: " + campaign.stats.error + "<br><br>" + "已报告: " + campaign.stats.email_reported
                    }
                    campaignRows.push([
                        escapeHtml(campaign.name),
                        campaign_date,
                        campaign.stats.sent,
                        campaign.stats.opened,
                        campaign.stats.clicked,
                        campaign.stats.submitted_data,
                        campaign.stats.email_reported,
                        "<span class=\"label " + label + "\" data-toggle=\"tooltip\" data-placement=\"right\" data-html=\"true\" title=\"" + quickStats + "\">" + statusName + "</span>",
                        "<div class='pull-right'><a class='btn btn-primary' href='/campaigns/" + campaign.id + "' data-toggle='tooltip' data-placement='left' title='查看结果'><i class='fas fa-chart-bar'></i></a><button class='btn btn-danger' onclick='deleteCampaign(" + i + ")' data-toggle='tooltip' data-placement='left' title='删除活动'><i class='fas fa-trash-can'></i></button></div>"
                    ])
                })
                campaignTable.rows.add(campaignRows).draw()
                // tooltip 初始化放在 draw() 之后：行节点此刻才进入 DOM，
                // 且全文档只做一次（原先在循环体内每条活动重复初始化）
                $('[data-toggle="tooltip"]').tooltip()
                animateCounter(document.getElementById('stat-total'), totalTargets);
                animateCounter(document.getElementById('stat-sent'), totalSent);
                animateCounter(document.getElementById('stat-opened'), totalOpened);
                animateCounter(document.getElementById('stat-clicked'), totalClicked);
                animateCounter(document.getElementById('stat-submitted'), totalSubmitted);
                animateCounter(document.getElementById('stat-reported'), totalReported);
                // 渲染趋势图
                try { generateTimelineChart(campaigns); } catch(e) { console.log('Chart error:', e); }
                // 指标卡片点击下钻到活动列表
                $("#dashboard .sa-stats .sa-stat-card")
                    .css("cursor", "pointer")
                    .attr("title", "点击查看活动列表")
                    .on("click", function () { window.location = '/campaigns'; });
            } else {
                $("#emptyMessage").show()
                // 没有活动数据时也展示系统状态与系统动态区块
                $("#dashboard").show().addClass("dashboard-empty")
            }
        })
        .error(function () {
            errorFlash("获取活动列表失败")
        })
})
