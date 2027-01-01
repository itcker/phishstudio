// DataTables 全局中文语言包
if (typeof $.fn.dataTable !== 'undefined') {
    $.extend(true, $.fn.dataTable.defaults, {
        language: {
            "sProcessing":   "处理中...",
            "sLengthMenu":   "_MENU_ 条/页",
            "sZeroRecords":  "没有找到匹配的记录",
            "sInfo":         "共 _TOTAL_ 条数据",
            "sInfoEmpty":    "共 0 页 / 0 条数据",
            "sInfoFiltered": "（筛选自 _MAX_ 条）",
            "sInfoPostFix":  "",
            "sSearch":       "搜索:",
            "sUrl":          "",
            "sEmptyTable":   "表中数据为空",
            "sLoadingRecords": "载入中...",
            "sInfoThousands":  ",",
            "oPaginate": {
                "sFirst":    "«",
                "sPrevious": "‹",
                "sNext":     "›",
                "sLast":     "»"
            },
            "oAria": {
                "sSortAscending":  ": 升序排列",
                "sSortDescending": ": 降序排列"
            }
        }
    });
}

function errorFlash(message) {
    $("#flashes").empty()
    $("#flashes").append("<div style=\"text-align:center\" class=\"alert alert-danger\">\
        <i class=\"fas fa-exclamation-circle\"></i> " + escapeHtml(message) + "</div>")
}

function successFlash(message) {
    $("#flashes").empty()
    $("#flashes").append("<div style=\"text-align:center\" class=\"alert alert-success\">\
        <i class=\"fas fa-check-circle\"></i> " + escapeHtml(message) + "</div>")
}

// Fade message after n seconds
function errorFlashFade(message, fade) {
    $("#flashes").empty()
    $("#flashes").append("<div style=\"text-align:center\" class=\"alert alert-danger\">\
        <i class=\"fas fa-exclamation-circle\"></i> " + escapeHtml(message) + "</div>")
    setTimeout(function(){
        $("#flashes").empty()
    }, fade * 1000);
}
// Fade message after n seconds
function successFlashFade(message, fade) {
    $("#flashes").empty()
    $("#flashes").append("<div style=\"text-align:center\" class=\"alert alert-success\">\
        <i class=\"fas fa-check-circle\"></i> " + escapeHtml(message) + "</div>")
    setTimeout(function(){
        $("#flashes").empty()
    }, fade * 1000);

}

function modalError(message) {
    $("#modal\\.flashes").empty().append("<div style=\"text-align:center\" class=\"alert alert-danger\">\
        <i class=\"fas fa-exclamation-circle\"></i> " + escapeHtml(message) + "</div>")
}

// CKEditor（主文件 gzip 后约 200KB）按需加载：三个编辑页原先在页面首屏
// 同步引入，但编辑器只在用户点「编辑/复制」时才实例化。首次需要时动态
// 注入主文件与 jQuery 适配器（先后顺序加载），就绪后执行回调；期间的
// 后续调用会排队，加载完成一并触发。dialogDefinition 等全局钩子原来在
// 页面加载时注册，库未加载时 CKEDITOR 未定义——须挪进回调（各页面用
// 标志位防重复绑定）。src 的 v 参数与模板引用共用同一版本号，升级时同步改。
var ckeditorState = { loading: false, loaded: false, callbacks: [] }
function ensureCKEditor(callback) {
    if (ckeditorState.loaded) {
        callback()
        return
    }
    ckeditorState.callbacks.push(callback)
    if (ckeditorState.loading) return
    ckeditorState.loading = true
    var base = '/js/src/vendor/ckeditor/'
    var finish = function () {
        ckeditorState.loaded = true
        ckeditorState.loading = false
        var cbs = ckeditorState.callbacks
        ckeditorState.callbacks = []
        for (var i = 0; i < cbs.length; i++) {
            try { cbs[i]() } catch (e) { console.error('CKEditor 回调执行失败:', e) }
        }
    }
    var adapter = document.createElement('script')
    adapter.src = base + 'adapters/jquery.js?v=20261128'
    adapter.onload = finish
    var main = document.createElement('script')
    main.src = base + 'ckeditor.js?v=20261128'
    main.onload = function () {
        // ckeditor.js 加载完毕（其内部的 versionCheck 默认赋值已执行）：
        // 关闭联网版本检查——内网离线环境必失败，弹「版本不安全」纯属噪音
        if (typeof CKEDITOR !== 'undefined') { CKEDITOR.config.versionCheck = false }
        document.head.appendChild(adapter)
    }
    document.head.appendChild(main)
}
window.ensureCKEditor = ensureCKEditor

function query(endpoint, method, data) {
    return $.ajax({
        url: "/api" + endpoint,
        method: method,
        data: JSON.stringify(data),
        dataType: "json",
        contentType: "application/json",
        beforeSend: function (xhr) {
            xhr.setRequestHeader('Authorization', 'Bearer ' + user.api_key);
        }
    })
}

function escapeHtml(text) {
    return $("<div/>").text(text).html()
}
window.escapeHtml = escapeHtml

function unescapeHtml(html) {
    return $("<div/>").html(html).text()
}

/**
 * 
 * @param {string} string - The input string to capitalize
 * 
 */
var capitalize = function (string) {
    return string.charAt(0).toUpperCase() + string.slice(1);
}

/*
Define our API Endpoints
*/
var api = {
    // campaigns contains the endpoints for /campaigns
    campaigns: {
        // get() - Queries the API for GET /campaigns
        get: function () {
            return query("/campaigns/", "GET", {})
        },
        // post() - Posts a campaign to POST /campaigns
        post: function (data) {
            return query("/campaigns/", "POST", data)
        },
        // summary() - Queries the API for GET /campaigns/summary
        summary: function () {
            return query("/campaigns/summary", "GET", {})
        }
    },
    // campaignId contains the endpoints for /campaigns/:id
    campaignId: {
        // get() - Queries the API for GET /campaigns/:id
        get: function (id) {
            return query("/campaigns/" + id, "GET", {}, true)
        },
        // delete() - Deletes a campaign at DELETE /campaigns/:id
        delete: function (id) {
            return query("/campaigns/" + id, "DELETE", {})
        },
        // results() - Queries the API for GET /campaigns/:id/results
        results: function (id) {
            return query("/campaigns/" + id + "/results", "GET", {}, true)
        },
        // complete() - Completes a campaign at POST /campaigns/:id/complete
        complete: function (id) {
            return query("/campaigns/" + id + "/complete", "GET", {}, true)
        },
        // launch() - 启动一个草稿（Created）状态的活动
        launch: function (id) {
            return query("/campaigns/" + id + "/launch", "POST", {}, true)
        },
        // summary() - Queries the API for GET /campaigns/summary
        summary: function (id) {
            return query("/campaigns/" + id + "/summary", "GET", {}, true)
        }
    },
    // groups contains the endpoints for /groups
    groups: {
        // get() - Queries the API for GET /groups
        get: function () {
            return query("/groups/", "GET", {})
        },
        // post() - Posts a group to POST /groups
        post: function (group) {
            return query("/groups/", "POST", group)
        },
        // summary() - Queries the API for GET /groups/summary
        summary: function () {
            return query("/groups/summary", "GET", {}, true)
        }
    },
    // groupId contains the endpoints for /groups/:id
    groupId: {
        // get() - Queries the API for GET /groups/:id
        get: function (id) {
            return query("/groups/" + id, "GET", {})
        },
        // put() - Puts a group to PUT /groups/:id
        put: function (group) {
            return query("/groups/" + group.id, "PUT", group)
        },
        // delete() - Deletes a group at DELETE /groups/:id
        delete: function (id) {
            return query("/groups/" + id, "DELETE", {})
        }
    },
    // templates contains the endpoints for /templates
    templates: {
        // get() - Queries the API for GET /templates
        get: function () {
            return query("/templates/", "GET", {})
        },
        // post() - Posts a template to POST /templates
        post: function (template) {
            return query("/templates/", "POST", template)
        }
    },
    // templateId contains the endpoints for /templates/:id
    templateId: {
        // get() - Queries the API for GET /templates/:id
        get: function (id) {
            return query("/templates/" + id, "GET", {})
        },
        // put() - Puts a template to PUT /templates/:id
        put: function (template) {
            return query("/templates/" + template.id, "PUT", template)
        },
        // delete() - Deletes a template at DELETE /templates/:id
        delete: function (id) {
            return query("/templates/" + id, "DELETE", {})
        }
    },
    // pages contains the endpoints for /pages
    pages: {
        // get() - Queries the API for GET /pages
        get: function () {
            return query("/pages/", "GET", {})
        },
        // post() - Posts a page to POST /pages
        post: function (page) {
            return query("/pages/", "POST", page)
        }
    },
    // pageId contains the endpoints for /pages/:id
    pageId: {
        // get() - Queries the API for GET /pages/:id
        get: function (id) {
            return query("/pages/" + id, "GET", {})
        },
        // put() - Puts a page to PUT /pages/:id
        put: function (page) {
            return query("/pages/" + page.id, "PUT", page)
        },
        // delete() - Deletes a page at DELETE /pages/:id
        delete: function (id) {
            return query("/pages/" + id, "DELETE", {})
        }
    },
    // SMTP contains the endpoints for /smtp
    SMTP: {
        // get() - Queries the API for GET /smtp
        get: function () {
            return query("/smtp/", "GET", {})
        },
        // post() - Posts a SMTP to POST /smtp
        post: function (smtp) {
            return query("/smtp/", "POST", smtp)
        }
    },
    // SMTPId contains the endpoints for /smtp/:id
    SMTPId: {
        // get() - Queries the API for GET /smtp/:id
        get: function (id) {
            return query("/smtp/" + id, "GET", {})
        },
        // health() - DNS 健康检查 GET /smtp/:id/health
        health: function (id) {
            return query("/smtp/" + id + "/health", "GET", {}, true)
        },
        // put() - Puts a SMTP to PUT /smtp/:id
        put: function (smtp) {
            return query("/smtp/" + smtp.id, "PUT", smtp)
        },
        // delete() - Deletes a SMTP at DELETE /smtp/:id
        delete: function (id) {
            return query("/smtp/" + id, "DELETE", {})
        }
    },
    // IMAP containts the endpoints for /imap/
    IMAP: {
        get: function() {
            return query("/imap/", "GET", {}, !1)
        },
        post: function(e) {
            return query("/imap/", "POST", e, !1)
        },
        validate: function(e) {
            return query("/imap/validate", "POST", e, true)
        },
        enabled: function() {
            return query("/imap/enabled", "GET", {}, true)
        }
    },
    // users contains the endpoints for /users
    users: {
        // get() - Queries the API for GET /users
        get: function () {
            return query("/users/", "GET", {}, true)
        },
        // post() - Posts a user to POST /users
        post: function (user) {
            return query("/users/", "POST", user, true)
        }
    },
    // userId contains the endpoints for /users/:id
    userId: {
        // get() - Queries the API for GET /users/:id
        get: function (id) {
            return query("/users/" + id, "GET", {}, true)
        },
        // put() - Puts a user to PUT /users/:id
        put: function (user) {
            return query("/users/" + user.id, "PUT", user, true)
        },
        // delete() - Deletes a user at DELETE /users/:id
        delete: function (id) {
            return query("/users/" + id, "DELETE", {}, true)
        }
    },
    webhooks: {
        get: function() {
            return query("/webhooks/", "GET", {})
        },
        post: function(webhook) {
            return query("/webhooks/", "POST", webhook)
        },
    },
    webhookId: {
        get: function(id) {
            return query("/webhooks/" + id, "GET", {})
        },
        put: function(webhook) {
            return query("/webhooks/" + webhook.id, "PUT", webhook, true)
        },
        delete: function(id) {
            return query("/webhooks/" + id, "DELETE", {})
        },
        ping: function(id) {
            return query("/webhooks/" + id + "/validate", "POST", {}, true)
        },
    },
    presetTemplates: {
        get: function() {
            return query("/preset_templates/", "GET", {}, true)
        }
    },
    presetImport: {
        post: function(req) {
            return query("/preset_templates/" + req.id + "/import", "POST", {}, true)
        }
    },
    presetPages: {
        get: function() {
            return query("/preset_pages/", "GET", {}, true)
        }
    },
    presetPageImport: {
        post: function(req) {
            return query("/preset_pages/" + req.id + "/import", "POST", {}, true)
        }
    },
    presetTrainingPages: {
        get: function() {
            return query("/preset_training_pages/", "GET", {}, true)
        }
    },
    presetTrainingImport: {
        post: function(req) {
            return query("/preset_training_pages/" + req.id + "/import", "POST", {}, true)
        }
    },
    // trainingPages contains the endpoints for /training_pages
    trainingPages: {
        get: function() {
            return query("/training_pages/", "GET", {})
        },
        post: function(tp) {
            return query("/training_pages/", "POST", tp)
        }
    },
    // trainingPageId contains the endpoints for /training_pages/:id
    trainingPageId: {
        get: function(id) {
            return query("/training_pages/" + id, "GET", {})
        },
        put: function(tp) {
            return query("/training_pages/" + tp.id, "PUT", tp)
        },
        delete: function(id) {
            return query("/training_pages/" + id, "DELETE", {})
        }
    },
    // import handles all of the "import" functions in the api
    import_email: function (req) {
        return query("/import/email", "POST", req)
    },
    // clone_site handles importing a site by url
    clone_site: function (req) {
        return query("/import/site", "POST", req)
    },
    // send_test_email sends an email to the specified email address
    send_test_email: function (req) {
        return query("/util/send_test_email", "POST", req, true)
    },
    reset: function () {
        return query("/reset", "POST", {}, true)
    },
    // logs contains the endpoints for log viewing
    logs: {
        get: function (params) {
            var qs = params ? '?' + $.param(params) : ''
            return query("/logs" + qs, "GET", {}, true)
        }
    },
    // audit contains the endpoints for audit log viewing (admin only)
    audit: {
        get: function (params) {
            var qs = params ? '?' + $.param(params) : ''
            return query("/audit/" + qs, "GET", {}, true)
        }
    },
    // ai contains the endpoints for AI features
    ai: {
        status: function () {
            return query("/ai/status", "GET", {}, true)
        },
        config: function () {
            return query("/ai/config", "GET", {}, true)
        },
        update_config: function (data) {
            return query("/ai/update-config", "POST", data, true)
        },
        generate_email: function (req) {
            return query("/ai/generate-email", "POST", req, true)
        },
        generate_training_page: function (req) {
            return query("/ai/generate-training-page", "POST", req, true)
        },
        score_email: function (req) {
            return query("/ai/score-email", "POST", req, true)
        },
        analyze_campaign: function (req) {
            return query("/ai/analyze-campaign", "POST", req, true)
        },
        chat: function (req) {
            return query("/ai/chat", "POST", req, true)
        }
    }
}
window.api = api

// Register our moment.js datatables listeners
$(document).ready(function () {
    // DataTables 默认中文语言（‹ › 箭头 + 共 X 页 / X 条数据）
    $.extend($.fn.dataTable.defaults, {
        language: {
            "sProcessing": "处理中...",
            "sLengthMenu": "_MENU_ 条/页",
            "sZeroRecords": "没有匹配结果",
            "sInfo": "共 _TOTAL_ 条数据",
            "sInfoEmpty": "共 0 页 / 0 条数据",
            "sInfoFiltered": "（筛选自 _MAX_ 条）",
            "sSearch": "搜索:",
            "sEmptyTable": "暂无数据",
            "sLoadingRecords": "载入中...",
            "sInfoThousands": ",",
            "oPaginate": {
                "sFirst": "«",
                "sPrevious": "‹",
                "sNext": "›",
                "sLast": "»"
            },
            "oAria": {
                "sSortAscending": ": 以升序排列此列",
                "sSortDescending": ": 以降序排列此列"
            }
        },
        // 左下角汇总：共 X 页 / X 条数据（含过滤态提示）
        infoCallback: function (settings, start, end, max, total, pre) {
            var pages = settings._iDisplayLength ? Math.ceil(total / settings._iDisplayLength) : 0
            var s = '共 ' + pages + ' 页 / ' + total + ' 条数据'
            if (total !== max) { s += '（筛选自 ' + max + ' 条）' }
            return s
        }
    });

    // Setup nav highlighting
    var path = location.pathname;
    $('.nav-sidebar li').each(function () {
        var $this = $(this);
        // if the current path is like this link, make it active
        if ($this.find("a").attr('href') === path) {
            $this.addClass('active');
        }
    })
    $.fn.dataTable.moment('YYYY-MM-DD HH:mm:ss');
    // 分页大小全站共享记忆：优先读 localStorage，用户在任何列表页切换每页条数后全站生效
    var savedPageSize = parseInt(localStorage.getItem('gophish.page_size'), 10)
    if (savedPageSize >= 10 && savedPageSize <= 100) {
        $.fn.dataTable.defaults.pageLength = savedPageSize
    }
    $(document).on('length.dt', function (e, settings, len) {
        localStorage.setItem('gophish.page_size', len)
    })
    // Setup tooltips
    $('[data-toggle="tooltip"]').tooltip()
});