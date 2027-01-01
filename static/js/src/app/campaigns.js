var labels = {
    "Created": "label-default",
    "In progress": "label-primary",
    "Queued": "label-info",
    "Completed": "label-success",
    "Emails Sent": "label-success",
    "Email Sent": "label-success",
    "Error": "label-danger",
    "Scheduled": "label-info",
    "Sending": "label-primary",
    "Retrying": "label-warning",
    "Success": "label-danger"
}

var statusNames = {
    "Created": "草稿",
    "In progress": "进行中",
    "Queued": "队列中",
    "Completed": "已完成",
    "Emails Sent": "已发送",
    "Email Sent": "已发送",
    "Error": "错误",
    "Scheduled": "已计划",
    "Sending": "发送中",
    "Retrying": "重试中",
    "Success": "成功"
}

// 启动草稿状态的活动（人工授权对外发信的唯一入口）
function launchCampaign(idx) {
    var c = campaigns[idx]
    Swal.fire({
        title: "确认启动演练？",
        html: "活动「" + escapeHtml(c.name) + "」将立即向 <b>" + c.stats.total + "</b> 名目标发送演练邮件。<br><br>" +
            "请确认已获得对外发送演练邮件的必要授权。",
        type: "warning",
        animation: false,
        showCancelButton: true,
        confirmButtonText: "启动",
        confirmButtonColor: "#E53935",
        cancelButtonText: "取消",
        reverseButtons: true,
        allowOutsideClick: false,
        showLoaderOnConfirm: true,
        preConfirm: function () {
            return new Promise(function (resolve, reject) {
                api.campaignId.launch(c.id)
                    .success(function () {
                        resolve()
                    })
                    .error(function (data) {
                        reject(data.responseJSON && data.responseJSON.message || "启动失败")
                    })
            })
        }
    }).then(function (result) {
        if (result.value) {
            Swal.fire({
                title: "活动已启动",
                text: "邮件正在发送，稍后刷新查看进展",
                type: "success",
                confirmButtonColor: BrandTheme.primary
            }).then(function () {
                location.reload()
            })
        }
    }).catch(Swal.noop)
    return true
}

var campaigns = []
var campaign = {}

function launch() {
    Swal.fire({
        title: "确认启动？",
        text: "这将安排活动启动。",
        type: "question",
        animation: false,
        showCancelButton: true,
        confirmButtonText: "启动",
        confirmButtonColor: BrandTheme.primary,
        reverseButtons: true,
        allowOutsideClick: false,
        showLoaderOnConfirm: true,
        preConfirm: function () {
            return new Promise(function (resolve, reject) {
                groups = []
                $("#users").select2("data").forEach(function (group) {
                    groups.push({
                        name: group.text
                    });
                })
                var send_by_date = $("#send_by_date").val()
                if (send_by_date != "") {
                    send_by_date = moment(send_by_date, "YYYY-MM-DD HH:mm").utc().format()
                }
                campaign = {
                    name: $("#name").val(),
                    template: {
                        name: $("#template").select2("data")[0].text
                    },
                    url: $("#url").val(),
                    page: {
                        name: $("#page").select2("data")[0].text
                    },
                    smtp: {
                        name: $("#profile").select2("data")[0].text
                    },
                    launch_date: moment($("#launch_date").val(), "YYYY-MM-DD HH:mm").utc().format(),
                    send_by_date: send_by_date || null,
                    groups: groups,
                }
                api.campaigns.post(campaign)
                    .success(function (data) {
                        resolve()
                        campaign = data
                    })
                    .error(function (data) {
                        $("#modal\\.flashes").empty().append("<div style=\"text-align:center\" class=\"alert alert-danger\">\
            <i class=\"fas fa-exclamation-circle\"></i> " + data.responseJSON.message + "</div>")
                        Swal.close()
                    })
            })
        }
    }).then(function (result) {
        if (result.value) {
            Swal.fire(
                '活动已安排！',
                '该活动已安排启动！',
                'success'
            ).then(function () {
                window.location = "/campaigns/" + campaign.id.toString()
            });
        }
    })
}

function sendTestEmail() {
    var test_email_request = {
        template: {
            name: $("#template").select2("data")[0].text
        },
        first_name: $("input[name=to_first_name]").val(),
        last_name: $("input[name=to_last_name]").val(),
        email: $("input[name=to_email]").val(),
        position: $("input[name=to_position]").val(),
        url: $("#url").val(),
        page: {
            name: $("#page").select2("data")[0].text
        },
        smtp: {
            name: $("#profile").select2("data")[0].text
        }
    }
    btnHtml = $("#sendTestModalSubmit").html()
    $("#sendTestModalSubmit").html('<i class="fas fa-spinner fa-spin"></i> 发送中')
    api.send_test_email(test_email_request)
        .success(function (data) {
            $("#sendTestEmailModal\\.flashes").empty().append("<div style=\"text-align:center\" class=\"alert alert-success\">\
            <i class=\"fas fa-check-circle\"></i> 邮件已发送！</div>")
            $("#sendTestModalSubmit").html(btnHtml)
        })
        .error(function (data) {
            $("#sendTestEmailModal\\.flashes").empty().append("<div style=\"text-align:center\" class=\"alert alert-danger\">\
            <i class=\"fas fa-exclamation-circle\"></i> " + data.responseJSON.message + "</div>")
            $("#sendTestModalSubmit").html(btnHtml)
        })
}

function dismiss() {
    $("#modal\\.flashes").empty();
    $("#name").val("");
    $("#template").val("").change();
    $("#page").val("").change();
    $("#url").val("");
    $("#profile").val("").change();
    $("#users").val("").change();
    $("#modal").modal('hide');
}

function deleteCampaign(idx) {
    Swal.fire({
        title: "确认删除？",
        text: "此操作不可撤销！",
        type: "warning",
        animation: false,
        showCancelButton: true,
        confirmButtonText: "删除 " + campaigns[idx].name,
        confirmButtonColor: "#E53935",
        reverseButtons: true,
        allowOutsideClick: false,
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

function setupOptions() {
    api.groups.summary()
        .success(function (summaries) {
            groups = summaries.groups
            if (groups.length == 0) {
                modalError("未找到用户组！请先创建用户组。")
                return false;
            } else {
                var group_s2 = $.map(groups, function (obj) {
                    obj.text = obj.name
                    obj.title = obj.num_targets + " 个目标"
                    return obj
                });
                $("#users.form-control").select2({
                    placeholder: "选择用户组",
                    data: group_s2,
                });
            }
        });
    api.templates.get()
        .success(function (templates) {
            if (templates.length == 0) {
                modalError("未找到邮件模板！请先创建模板。")
                return false
            } else {
                var template_s2 = $.map(templates, function (obj) {
                    obj.text = obj.name
                    return obj
                });
                var template_select = $("#template.form-control")
                template_select.select2({
                    placeholder: "选择邮件模板",
                    data: template_s2,
                });
                if (templates.length === 1) {
                    template_select.val(template_s2[0].id)
                    template_select.trigger('change.select2')
                }
            }
        });
    api.pages.get()
        .success(function (pages) {
            if (pages.length == 0) {
                modalError("未找到钓鱼页面！请先创建页面。")
                return false
            } else {
                var page_s2 = $.map(pages, function (obj) {
                    obj.text = obj.name
                    return obj
                });
                var page_select = $("#page.form-control")
                page_select.select2({
                    placeholder: "选择钓鱼页面",
                    data: page_s2,
                });
                if (pages.length === 1) {
                    page_select.val(page_s2[0].id)
                    page_select.trigger('change.select2')
                }
            }
        });
    api.SMTP.get()
        .success(function (profiles) {
            if (profiles.length == 0) {
                modalError("未找到发件配置！请先创建配置。")
                return false
            } else {
                var profile_s2 = $.map(profiles, function (obj) {
                    obj.text = obj.name
                    return obj
                });
                var profile_select = $("#profile.form-control")
                profile_select.select2({
                    placeholder: "选择发件配置",
                    data: profile_s2,
                }).select2("val", profile_s2[0]);
                if (profiles.length === 1) {
                    profile_select.val(profile_s2[0].id)
                    profile_select.trigger('change.select2')
                }
            }
        });
}

function edit(campaign) {
    setupOptions();
}

function copy(idx) {
    setupOptions();
    api.campaignId.get(campaigns[idx].id)
        .success(function (campaign) {
            $("#name").val("副本 - " + campaign.name)
            if (!campaign.template.id) {
                $("#template").val("").change();
                $("#template").select2({
                    placeholder: campaign.template.name
                });
            } else {
                $("#template").val(campaign.template.id.toString());
                $("#template").trigger("change.select2")
            }
            if (!campaign.page.id) {
                $("#page").val("").change();
                $("#page").select2({
                    placeholder: campaign.page.name
                });
            } else {
                $("#page").val(campaign.page.id.toString());
                $("#page").trigger("change.select2")
            }
            if (!campaign.smtp.id) {
                $("#profile").val("").change();
                $("#profile").select2({
                    placeholder: campaign.smtp.name
                });
            } else {
                $("#profile").val(campaign.smtp.id.toString());
                $("#profile").trigger("change.select2")
            }
            $("#url").val(campaign.url)
        })
        .error(function (data) {
            $("#modal\\.flashes").empty().append("<div style=\"text-align:center\" class=\"alert alert-danger\">\
            <i class=\"fas fa-exclamation-circle\"></i> " + data.responseJSON.message + "</div>")
        })
}

$(document).ready(function () {
    // 项目已移除 Glyphicons 字体，需将选择器图标映射到 Font Awesome，否则显示为乱码方块
    var dtIcons = {
        "time": "fas fa-clock",
        "date": "fas fa-calendar",
        "up": "fas fa-chevron-up",
        "down": "fas fa-chevron-down",
        "previous": "fas fa-chevron-left",
        "next": "fas fa-chevron-right",
        "today": "fas fa-crosshairs",
        "clear": "fas fa-trash-can",
        "close": "fas fa-times"
    }
    $("#launch_date").datetimepicker({
        "widgetPositioning": {
            "vertical": "bottom"
        },
        "icons": dtIcons,
        "showTodayButton": true,
        "defaultDate": moment(),
        "format": "YYYY-MM-DD HH:mm"
    })
    $("#send_by_date").datetimepicker({
        "widgetPositioning": {
            "vertical": "bottom"
        },
        "icons": dtIcons,
        "showTodayButton": true,
        "useCurrent": false,
        "format": "YYYY-MM-DD HH:mm"
    })
    $('.modal').on('hidden.bs.modal', function (event) {
        $(this).removeClass('fv-modal-stack');
        $('body').data('fv_open_modals', $('body').data('fv_open_modals') - 1);
    });
    $('.modal').on('shown.bs.modal', function (event) {
        if (typeof ($('body').data('fv_open_modals')) == 'undefined') {
            $('body').data('fv_open_modals', 0);
        }
        if ($(this).hasClass('fv-modal-stack')) {
            return;
        }
        $(this).addClass('fv-modal-stack');
        $('body').data('fv_open_modals', $('body').data('fv_open_modals') + 1);
        $(this).css('z-index', 1040 + (10 * $('body').data('fv_open_modals')));
        $('.modal-backdrop').not('.fv-modal-stack').css('z-index', 1039 + (10 * $('body').data('fv_open_modals')));
        $('.modal-backdrop').not('fv-modal-stack').addClass('fv-modal-stack');
    });
    $(document).on('hidden.bs.modal', '.modal', function () {
        $('.modal:visible').length && $(document.body).addClass('modal-open');
    });
    $('#modal').on('hidden.bs.modal', function (event) {
        dismiss()
    });
    api.campaigns.summary()
        .success(function (data) {
            campaigns = data.campaigns
            $("#loading").hide()
            if (campaigns.length > 0) {
                $("#campaignTable").show()
                $("#campaignTableArchive").show()

                activeCampaignsTable = $("#campaignTable").DataTable({
                    columnDefs: [{
                        orderable: false,
                        targets: "no-sort"
                    }, {
                        width: "35%",
                        targets: 0
                    }, {
                        width: "25%",
                        targets: 1
                    }, {
                        width: "15%",
                        targets: 2
                    }, {
                        width: "25%",
                        targets: 3
                    }],
                    order: [
                        [1, "desc"]
                    ],

                });
                archivedCampaignsTable = $("#campaignTableArchive").DataTable({
                    columnDefs: [{
                        orderable: false,
                        targets: "no-sort"
                    }, {
                        width: "35%",
                        targets: 0
                    }, {
                        width: "25%",
                        targets: 1
                    }, {
                        width: "15%",
                        targets: 2
                    }, {
                        width: "25%",
                        targets: 3
                    }],
                    order: [
                        [1, "desc"]
                    ],

                });
                rows = {
                    'active': [],
                    'archived': []
                }
                $.each(campaigns, function (i, campaign) {
                    label = labels[campaign.status] || "label-default";
                    var statusName = statusNames[campaign.status] || campaign.status;

                    var launchDate;
                    if (moment(campaign.launch_date).isAfter(moment())) {
                        launchDate = "计划启动: " + moment(campaign.launch_date).format('YYYY-MM-DD HH:mm:ss')
                        var quickStats = launchDate + "<br><br>" + "收件人数量: " + campaign.stats.total
                    } else {
                        launchDate = "启动时间: " + moment(campaign.launch_date).format('YYYY-MM-DD HH:mm:ss')
                        var quickStats = launchDate + "<br><br>" + "收件人数量: " + campaign.stats.total + "<br><br>" + "已打开: " + campaign.stats.opened + "<br><br>" + "已点击: " + campaign.stats.clicked + "<br><br>" + "已提交凭据: " + campaign.stats.submitted_data + "<br><br>" + "错误: " + campaign.stats.error + "<br><br>" + "已报告: " + campaign.stats.email_reported
                    }

                    // 草稿（Created）状态：提供人工启动入口——这是对外发信的唯一授权动作
                    var launchBtn = ""
                    if (campaign.status == 'Created') {
                        launchBtn = "<button class='btn btn-success' onclick='launchCampaign(" + i + ")' data-toggle='tooltip' data-placement='left' title='启动演练（人工授权发信）'>\
                    <i class=\"fas fa-play\"></i>\
                    </button>"
                    }
                    var row = [
                        escapeHtml(campaign.name),
                        moment(campaign.created_date).format('YYYY-MM-DD HH:mm:ss'),
                        "<span class=\"label " + label + "\" data-toggle=\"tooltip\" data-placement=\"right\" data-html=\"true\" title=\"" + quickStats + "\">" + statusName + "</span>",
                        "<div class='pull-right'>" + launchBtn + "<a class='btn btn-primary' href='/campaigns/" + campaign.id + "' data-toggle='tooltip' data-placement='left' title='查看结果'>\
                    <i class='fas fa-chart-bar'></i>\
                    </a>\
            <span data-toggle='modal' data-backdrop='static' data-target='#modal'><button class='btn btn-primary' data-toggle='tooltip' data-placement='left' title='复制活动' onclick='copy(" + i + ")'>\
                    <i class='fas fa-copy'></i>\
                    </button></span>\
                    <button class='btn btn-danger' onclick='deleteCampaign(" + i + ")' data-toggle='tooltip' data-placement='left' title='删除活动'>\
                    <i class='fas fa-trash-can'></i>\
                    </button></div>"
                    ]
                    if (campaign.status == 'Completed') {
                        rows['archived'].push(row)
                    } else {
                        rows['active'].push(row)
                    }
                })
                activeCampaignsTable.rows.add(rows['active']).draw()
                archivedCampaignsTable.rows.add(rows['archived']).draw()
                $('[data-toggle="tooltip"]').tooltip()
            } else {
                $("#emptyMessage, #emptyMessageArchive").show()
            }
        })
        .error(function () {
            $("#loading").hide()
            errorFlash("获取活动列表失败")
        })
    $.fn.select2.defaults.set("width", "100%");
    $.fn.select2.defaults.set("dropdownParent", $("#modal_body"));
    $.fn.select2.defaults.set("theme", "bootstrap");
    $.fn.select2.defaults.set("sorter", function (data) {
        return data.sort(function (a, b) {
            if (a.text.toLowerCase() > b.text.toLowerCase()) {
                return 1;
            }
            if (a.text.toLowerCase() < b.text.toLowerCase()) {
                return -1;
            }
            return 0;
        });
    })
})

