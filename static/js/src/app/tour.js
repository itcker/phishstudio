/* ==========================================================================
 * 使用指引（Tour）：自研轻量引导引擎，零外部依赖。
 *
 * 两层引导：
 *   1) 新手导览（onboarding）——沿真实演练工作流跨页面推进：
 *      授权 → 建组 → 模板 → 发件 → 活动 → 度量/培训；
 *   2) 页内指引——每个关键页面 3-5 步的局部操作指引。
 *
 * 锚定方式：目标元素带 data-tour 属性（界面改版只要属性在指引就不断）。
 * 状态：localStorage tourState（跨页续播，落错页面视为放弃自动清除）、
 *       tourOnboardingSeen（首登提示只问一次）。
 * ========================================================================== */

(function () {
    'use strict';

    var STATE_KEY = 'tourState';
    var SEEN_KEY = 'tourOnboardingSeen';

    /* ---------- 导览数据 ---------- */

    var TOURS = {
        // 新手导览：跨页面工作流（约 3 分钟）
        onboarding: [
            {
                title: '欢迎使用PhishStudio',
                content: '平台覆盖「授权 → 建组 → 演练 → 度量 → 培训」全流程。接下来用 2 分钟，沿一次真实演练的顺序带你走一遍。',
                target: '[data-tour="nav"]', placement: 'right',
                path: '/'
            },
            {
                title: '这里是导航菜单',
                content: '目标管理、模板管理、发件配置是演练的「准备区」；钓鱼活动是「执行区」；仪表盘和凭据报表是「度量区」。现在先从合规第一步开始——点「下一步」带你去看授权书。',
                target: '[data-tour="nav"]', placement: 'right'
            },
            {
                title: '第一步：把「授权」落在纸面上',
                content: '钓鱼演练的对象是自己的员工，必须先有书面授权。文档中心内置授权书生成器：填表单、右侧实时出 A4 预览、下载 Word 签字归档。',
                target: '[data-tour="docs-form"]', placement: 'right',
                path: '/docs'
            },
            {
                title: '第二步：准备目标名单',
                content: '不用手工整理表格——「目录同步」页对接企业 AD/LDAP，按部门一键同步目标分组，中文名自动拆姓和名（含复姓）。',
                target: '.page-tabs', placement: 'bottom',
                path: '/groups'
            },
            {
                title: '第三步：挑一套演练模板',
                content: '模板管理内置 20 套邮件模板（含 2 套附件演练）+ 9 套钓鱼页面 + 5 套培训页面，覆盖银行年审、税务核查、OA 待办等常见类目，点「邮件模板库」即可预览导入。',
                target: '[data-tour="tpl-library"]', placement: 'bottom',
                path: '/templates'
            },
            {
                title: '第四步：配置发信通道',
                content: '在发件配置里填入企业发信邮箱，然后务必点「发送测试邮件」和健康体检——SPF/DMARC/黑名单问题在演练开始前就暴露，不靠发送失败来发现。',
                target: '[data-tour="smtp-new"]', placement: 'bottom',
                path: '/sending_profiles'
            },
            {
                title: '第五步：创建演练活动',
                content: '选目标组、模板、页面、发信通道，定启动时间。注意：平台刻意不提供无人值守发送——正式发信前永远有一个人工确认环节，这是设计底线。',
                target: '[data-tour="camp-new"]', placement: 'bottom',
                path: '/campaigns'
            },
            {
                title: '最后：数据会自己说话',
                content: '演练发出后回到仪表盘看实时指标；中招员工的凭据、设备、时间线都在结果页，可一键派发培训。有具体页面不会用，随时点右上角的 ❓ 按钮。祝演练顺利！',
                target: '[data-tour="dash-stats"]', placement: 'bottom',
                path: '/'
            }
        ],

        // ---------- 页内指引 ----------
        dashboard: [
            { title: '核心指标', content: '发送 / 打开 / 点击 / 提交 / 上报五项指标实时刷新，演练开始后这里最先有反应。', target: '[data-tour="dash-stats"]', placement: 'bottom', path: '/' },
            { title: '演练趋势与凭据分析', content: '左面板默认展示凭据分析（弱口令占比、强度分布）；切到「成功率趋势」看各活动点击率走势。', target: '[data-tour="dash-trend"]', placement: 'bottom' },
            { title: '实时动态', content: '员工与邮件的每次交互按时间倒序滚动显示，最新事件在最上面。', target: '[data-tour="dash-activity"]', placement: 'left' }
        ],
        groups: [
            { title: '两个页签', content: '「用户与组」手工维护分组；「目录同步」对接 AD/LDAP 自动同步——两条路都通向同一份目标名单。', target: '.page-tabs', placement: 'bottom', path: '/groups' },
            { title: '新建分组', content: '点这里创建空分组，随后可在组内逐个添加或批量导入目标。', target: '[data-tour="groups-new"]', placement: 'bottom' },
            { title: '去目录同步', content: '有企业目录？切到「目录同步」页签配置服务器，按部门一键同步，省掉手工维护。', target: '.page-tabs', placement: 'bottom' }
        ],
        ldap: [
            { title: '目录同步', content: '填入 AD/LDAP 服务器地址与字段映射（默认已适配 AD），连接支持 LDAPS/StartTLS 加密。', target: '[data-tour="ldap-form"]', placement: 'right', path: '/ldap' },
            { title: '先测试连接', content: '保存前先点「测试连接」，通了再同步，避免配错来回试。', target: '[data-tour="ldap-test"]', placement: 'bottom' },
            { title: '按部门同步', content: '选择要演练的部门，一键同步为「部门：xxx」分组；重复同步只刷新成员，不会重复建行。', target: '[data-tour="ldap-sync"]', placement: 'bottom' }
        ],
        templates: [
            { title: '先看预设库', content: '「邮件模板库」里有 20 套预设（含 2 套附件演练），预览后一键导入，比从空白建快得多。', target: '[data-tour="tpl-library"]', placement: 'bottom', path: '/templates' },
            { title: '自建模板', content: '预设不贴合？点这里新建，正文支持富文本编辑与邮件变量。', target: '[data-tour="tpl-new"]', placement: 'bottom' },
            { title: 'AI 帮你写', content: '顶栏的 AI 助手（💬 按钮）可以按场景直接生成演练文案初稿，改改就能用。', target: '#aiChatToggle', placement: 'bottom' }
        ],
        landing_pages: [
            { title: '钓鱼页面', content: '9 套预设钓鱼页覆盖登录、年审、审批等场景；导入预设时会自动带上配套培训页。', target: '.list-toolbar', placement: 'bottom', path: '/landing_pages' },
            { title: '克隆真实站点', content: '「导入站点」可以抓取一个真实页面作为起点，再改成演练用途（注意仅限授权目标）。', target: '.list-toolbar', placement: 'bottom' }
        ],
        training_pages: [
            { title: '培训页面', content: '中招员工收到的安全教育内容在这里维护，支持图文与在线测验（单选/多选）。', target: '.list-toolbar', placement: 'bottom', path: '/training_pages' },
            { title: '与钓鱼页挂接', content: '钓鱼页挂上培训页后，员工提交凭据看到的第一个页面就能原地切换为教育内容——趁热打铁。', target: '.list-toolbar', placement: 'bottom' }
        ],
        sending_profiles: [
            { title: '发件配置', content: '每一行是一个发信通道（企业邮箱 / 中继），活动创建时选用。', target: '.list-toolbar', placement: 'bottom', path: '/sending_profiles' },
            { title: '新建后先体检', content: '保存配置后点每行的 ❤ 按钮：SPF/DMARC/MX/黑名单一键体检评分，送达问题提前暴露。', target: '[data-tour="smtp-new"]', placement: 'bottom' },
            { title: '防护通道检验', content: '想验证邮件网关/杀软真的在拦截？用 EICAR 无害测试样本发一封试试（建议先和 IT 打好招呼）。', target: '[data-tour="smtp-eicar"]', placement: 'bottom' }
        ],
        campaigns: [
            { title: '创建活动', content: '向导式创建：目标组 → 模板 → 钓鱼页 → 发信通道 → 启动时间，四步配齐。', target: '[data-tour="camp-new"]', placement: 'bottom', path: '/campaigns' },
            { title: '草稿与启动', content: '新建的活动默认是草稿（或定时），列表里点 ▶ 才真正启动——发送前还有一次人工确认弹窗。', target: '.table', placement: 'top' },
            { title: '克隆复用', content: '季度演练直接克隆上一场，换个日期就能重跑，历史配置原样带过来。', target: '.table', placement: 'top' }
        ],
        credentials: [
            { title: '凭据报表', content: '汇总全部演练捕获的凭据提交：弱口令占比、强度分布、风险模式——写给管理层看的安全整改依据。', target: '[data-tour="cred-cards"]', placement: 'bottom', path: '/credentials' },
            { title: '明细与筛选', content: '按活动/强度/模式筛选；密码默认打码（点击切换显示），每次查看与导出都记审计。', target: '#credBody', placement: 'top' },
            { title: '导出报告', content: '一键导出 CSV（Excel 直接打开），用于汇报与留档。', target: '[data-tour="cred-export"]', placement: 'bottom' }
        ],
        eml: [
            { title: '邮件分析', content: '把可疑邮件（.eml 文件）拖进来或点击上传，平台自动解析发件链、SPF/DKIM/DMARC、链接与附件风险。', target: '[data-tour="eml-upload"]', placement: 'bottom', path: '/eml' },
            { title: 'AI 研判', content: '结构化结果出来后，可再点「AI 研判」给出结论、攻击类型与处置建议——日常安全运营同样可用。', target: '[data-tour="eml-upload"]', placement: 'bottom' }
        ],
        docs: [
            { title: '演练授权书', content: '左侧填表，右侧实时生成 A4 排版预览；关联演练活动可自动带出名称、人数与时间窗口。', target: '[data-tour="docs-form"]', placement: 'right', path: '/docs' },
            { title: '下载与打印', content: '一键下载 Word 版或打印 PDF；每次下载会记入审计日志，合规链条完整。', target: '[data-tour="docs-actions"]', placement: 'bottom' }
        ],
        audit: [
            { title: '审计日志', content: '登录、改模板、启动演练、下载授权书等关键动作全部留痕。', target: '[data-tour="audit-filter"]', placement: 'bottom', path: '/audit' },
            { title: '按人/动作追溯', content: '支持按来源（Web/API）、动作、关键词组合筛选；「启动演练」行是授权动作，请重点核对。', target: '[data-tour="audit-filter"]', placement: 'bottom' }
        ],
        users: [
            { title: '用户管理', content: '管理员/普通用户两级权限；审计等敏感页仅管理员可见。', target: '.list-toolbar', placement: 'bottom', path: '/users' },
            { title: '账户安全', content: '支持一键锁定禁用、重置密钥；首次登录强制改密，弱口令实时拦截。', target: '.table', placement: 'top' }
        ]
    };

    // 页面路径 → 页内 tour 的映射（前缀匹配，详情页如 /campaigns/7 归入 campaigns）
    var PAGE_TOUR = [
        { prefix: '/', id: 'dashboard', exact: true },
        { prefix: '/groups', id: 'groups' },
        { prefix: '/ldap', id: 'ldap' },
        { prefix: '/templates', id: 'templates' },
        { prefix: '/landing_pages', id: 'landing_pages' },
        { prefix: '/training_pages', id: 'training_pages' },
        { prefix: '/sending_profiles', id: 'sending_profiles' },
        { prefix: '/campaigns', id: 'campaigns' },
        { prefix: '/credentials', id: 'credentials' },
        { prefix: '/eml', id: 'eml' },
        { prefix: '/docs', id: 'docs' },
        { prefix: '/audit', id: 'audit' },
        { prefix: '/users', id: 'users' }
    ];

    /* ---------- 引擎 ---------- */

    var current = null;   // {tourId, idx}
    var els = {};

    function pathOf(url) { try { return new URL(url, location.origin).pathname; } catch (e) { return location.pathname; } }

    function saveState(tourId, idx) { localStorage.setItem(STATE_KEY, JSON.stringify({ t: tourId, i: idx })); }
    function clearState() { localStorage.removeItem(STATE_KEY); }

    function build() {
        if (els.stage) return;
        els.stage = document.createElement('div');
        els.stage.className = 'tour-stage';
        els.hole = document.createElement('div');
        els.hole.className = 'tour-hole';
        els.tip = document.createElement('div');
        els.tip.className = 'tour-tip';
        els.stage.appendChild(els.hole);
        els.stage.appendChild(els.tip);
        document.body.appendChild(els.stage);
        window.addEventListener('resize', position);
        window.addEventListener('scroll', position, true);
    }

    function show(tourId, idx) {
        var steps = TOURS[tourId];
        if (!steps || idx < 0 || idx >= steps.length) { hide(); return; }
        build();
        current = { tourId: tourId, idx: idx };
        var s = steps[idx];
        var target = s.target ? document.querySelector(s.target) : null;

        els.stage.style.display = 'block';
        document.body.classList.add('tour-active');

        var html = '<div class="tour-count">第 ' + (idx + 1) + ' / ' + steps.length + ' 步</div>' +
            '<div class="tour-title">' + s.title + '</div>' +
            '<div class="tour-content">' + s.content + '</div>' +
            '<div class="tour-foot"><span class="tour-skip">跳过指引</span><span class="tour-dots">' +
            steps.map(function (_, i) { return '<i class="' + (i === idx ? 'on' : '') + '"></i>'; }).join('') +
            '</span><span class="tour-btns">' +
            (idx > 0 ? '<button class="tour-btn" data-act="prev">上一步</button>' : '') +
            '<button class="tour-btn primary" data-act="next">' + (idx === steps.length - 1 ? '完成' : '下一步') + '</button>' +
            '</span></div>';
        els.tip.innerHTML = html;

        els.tip.onclick = function (e) {
            var act = e.target && e.target.getAttribute && e.target.getAttribute('data-act');
            if (act === 'prev') { show(tourId, current.idx - 1); }
            else if (act === 'next') { next(); }
            else if (e.target.classList.contains('tour-skip')) { finish(false); }
        };

        els._target = target;
        els._placement = s.placement || 'bottom';
        if (target) {
            try { target.scrollIntoView({ block: 'center', behavior: 'smooth' }); } catch (e) { target.scrollIntoView(); }
            setTimeout(position, 350);
        } else {
            els.hole.style.display = 'none';
            els.tip.classList.add('center');
            positionCenter();
            return;
        }
        els.hole.style.display = 'block';
        els.tip.classList.remove('center');
        position();
    }

    function positionCenter() {
        els.tip.style.left = '';
        els.tip.style.top = '';
        els.tip.style.right = '';
        els.tip.style.bottom = '';
        els.tip.style.transform = 'translate(-50%, -50%)';
        els.tip.style.left = '50%';
        els.tip.style.top = '50%';
    }

    function position() {
        if (!current || !els._target) return;
        var r = els._target.getBoundingClientRect();
        if (!r.width && !r.height) { positionCenter(); return; }
        var pad = 6;
        els.hole.style.left = (r.left - pad) + 'px';
        els.hole.style.top = (r.top - pad) + 'px';
        els.hole.style.width = (r.width + pad * 2) + 'px';
        els.hole.style.height = (r.height + pad * 2) + 'px';

        els.tip.style.transform = '';
        var tip = els.tip.getBoundingClientRect();
        var gap = 14;
        var left = 0, top = 0;
        var p = els._placement;
        if (p === 'left' || p === 'right') {
            top = r.top + r.height / 2 - tip.height / 2;
            left = p === 'right' ? r.right + gap : r.left - tip.width - gap;
        } else {
            left = r.left + r.width / 2 - tip.width / 2;
            top = p === 'bottom' ? r.bottom + gap : r.top - tip.height - gap;
        }
        // 视口夹取
        left = Math.max(12, Math.min(left, window.innerWidth - tip.width - 12));
        top = Math.max(60, Math.min(top, window.innerHeight - tip.height - 12));
        els.tip.style.left = left + 'px';
        els.tip.style.top = top + 'px';
    }

    function next() {
        var steps = TOURS[current.tourId];
        var ni = current.idx + 1;
        if (ni >= steps.length) { finish(true); return; }
        var nextPath = steps[ni].path;
        if (nextPath && pathOf(nextPath) !== location.pathname) {
            saveState(current.tourId, ni);
            location.href = nextPath;   // 新页面 init() 里续播
            hide(true);
        } else {
            show(current.tourId, ni);
        }
    }

    function finish(completed) {
        clearState();
        hide();
        if (current && current.tourId === 'onboarding') {
            localStorage.setItem(SEEN_KEY, '1');
        }
        if (completed && window.Swal) {
            var name = current && TOURS[current.tourId] && current.tourId === 'onboarding' ? '新手导览' : '本页指引';
            Swal.fire({ title: '指引完成', text: name + '结束，随时可从导航栏 ❓ 按钮重新打开。', timer: 2200, showConfirmButton: false });
        }
    }

    function hide(keepState) {
        if (els.stage) els.stage.style.display = 'none';
        document.body.classList.remove('tour-active');
        if (!keepState) { current = null; }
    }

    window.Tour = {
        start: function (tourId) { clearState(); show(tourId, 0); },
        pageTourId: function () {
            var p = location.pathname;
            for (var i = 0; i < PAGE_TOUR.length; i++) {
                var m = PAGE_TOUR[i];
                if (m.exact ? p === m.prefix : p.indexOf(m.prefix) === 0) return m.id;
            }
            return null;
        }
    };

    /* ---------- 初始化 ---------- */

    document.addEventListener('DOMContentLoaded', function () {
        // 1) 跨页续播：state 存在且当前页匹配下一步的 path → 继续
        try {
            var st = JSON.parse(localStorage.getItem(STATE_KEY) || 'null');
            if (st && TOURS[st.t] && TOURS[st.t][st.i]) {
                var want = TOURS[st.t][st.i].path;
                if (want && pathOf(want) === location.pathname) {
                    setTimeout(function () { show(st.t, st.i); }, 700);
                    return;
                }
                clearState();   // 落错页面：视为放弃
            }
        } catch (e) { clearState(); }

        // 2) 首登提示（只问一次，仪表盘页）
        if (location.pathname === '/' && !localStorage.getItem(SEEN_KEY) && typeof user !== 'undefined') {
            localStorage.setItem(SEEN_KEY, '1');
            setTimeout(function () {
                if (!window.Swal) return;
                Swal.fire({
                    title: '第一次使用？',
                    html: '用 2 分钟沿真实演练流程走一遍：<b>授权 → 建组 → 模板 → 发信 → 活动</b>。<br><span style="font-size:12px;color:#999">之后随时可从导航栏 ❓ 按钮重新打开</span>',
                    icon: 'question',
                    showCancelButton: true,
                    confirmButtonText: '开始导览',
                    confirmButtonColor: (window.BrandTheme && BrandTheme.primary) || '#00BCD4',
                    cancelButtonText: '暂不需要'
                }).then(function (r) { if (r.value) window.Tour.start('onboarding'); });
            }, 1200);
        }

        // 3) 导航栏帮助按钮：当前页有指引播页内的，否则问要不要看新手导览
        var btn = document.getElementById('tourHelpBtn');
        if (btn) {
            btn.addEventListener('click', function () {
                var pid = window.Tour.pageTourId();
                if (pid && TOURS[pid]) { window.Tour.start(pid); return; }
                if (window.Swal) {
                    Swal.fire({
                        title: '使用指引',
                        text: '本页暂无专属指引，要看整体的新手导览吗？',
                        icon: 'question',
                        showCancelButton: true,
                        confirmButtonText: '看新手导览',
                        confirmButtonColor: (window.BrandTheme && BrandTheme.primary) || '#00BCD4',
                        cancelButtonText: '取消'
                    }).then(function (r) { if (r.value) window.Tour.start('onboarding'); });
                }
            });
        }
    });
})();
