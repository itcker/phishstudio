var profiles = []

// Attempts to send a test email by POSTing to /campaigns/
function sendTestEmail() {
    var headers = [];
    $.each($("#headersTable").DataTable().rows().data(), function (i, header) {
        headers.push({
            key: unescapeHtml(header[0]),
            value: unescapeHtml(header[1]),
        })
    })
    var test_email_request = {
        template: {},
        first_name: $("input[name=to_first_name]").val(),
        last_name: $("input[name=to_last_name]").val(),
        email: $("input[name=to_email]").val(),
        position: $("input[name=to_position]").val(),
        url: '',
        smtp: {
            from_address: $("#from").val(),
            host: $("#host").val(),
            username: $("#username").val(),
            password: $("#password").val(),
            ignore_cert_errors: $("#ignore_cert_errors").prop("checked"),
            headers: headers,
        }
    }
    btnHtml = $("#sendTestModalSubmit").html()
    $("#sendTestModalSubmit").html('<i class="fas fa-spinner fa-spin"></i> 发送中')
    // Send the test email
    api.send_test_email(test_email_request)
        .success(function (data) {
            $("#sendTestEmailModal\\.flashes").empty().append("<div style=\"text-align:center\" class=\"alert alert-success\">\
	    <i class=\"fas fa-check-circle\"></i> 邮件已发送！</div>")
            $("#sendTestModalSubmit").html(btnHtml)
        })
        .error(function (data) {
            $("#sendTestEmailModal\\.flashes").empty().append("<div style=\"text-align:center\" class=\"alert alert-danger\">\
	    <i class=\"fas fa-exclamation-circle\"></i> " + escapeHtml(data.responseJSON.message) + "</div>")
            $("#sendTestModalSubmit").html(btnHtml)
        })
}

// Save attempts to POST to /smtp/
function save(idx) {
    var profile = {
        headers: []
    }
    $.each($("#headersTable").DataTable().rows().data(), function (i, header) {
        profile.headers.push({
            key: unescapeHtml(header[0]),
            value: unescapeHtml(header[1]),
        })
    })
    profile.name = $("#name").val()
    profile.interface_type = $("#interface_type").val()
    profile.from_address = $("#from").val()
    profile.host = $("#host").val()
    profile.username = $("#username").val()
    profile.password = $("#password").val()
    profile.ignore_cert_errors = $("#ignore_cert_errors").prop("checked")
    if (idx != -1) {
        profile.id = profiles[idx].id
        api.SMTPId.put(profile)
            .success(function (data) {
                successFlash("发件配置修改成功！")
                load()
                dismiss()
            })
            .error(function (data) {
                modalError(data.responseJSON.message)
            })
    } else {
        // Submit the profile
        api.SMTP.post(profile)
            .success(function (data) {
                successFlash("发件配置添加成功！")
                load()
                dismiss()
            })
            .error(function (data) {
                modalError(data.responseJSON.message)
            })
    }
}

function dismiss() {
    $("#modal\\.flashes").empty()
    $("#name").val("")
    $("#interface_type").val("SMTP")
    $("#from").val("")
    $("#host").val("")
    $("#username").val("")
    $("#password").val("")
    $("#ignore_cert_errors").prop("checked", true)
    $("#headersTable").dataTable().DataTable().clear().draw()
    $("#modal").modal('hide')
}

var dismissSendTestEmailModal = function () {
    $("#sendTestEmailModal\\.flashes").empty()
    $("#sendTestModalSubmit").html("<i class='fas fa-envelope'></i> 发送")
}

// EICAR 标准测试文件下载：无害样本，用于检验邮件网关/终端杀软的拦截能力
function downloadEICAR() {
    Swal.fire({
        title: "防护通道检验（EICAR）",
        html: "EICAR 是反病毒行业约定的<b>无害测试样本</b>（68 字节标准字符串，所有杀毒软件都会按病毒处理，但不含任何可执行代码）。<br><br>" +
            "<b>用法：</b>下载后把它作为附件，经当前发信通道发到 IT 自有的测试邮箱——<br>" +
            "· 邮件被网关退信/隔离 → 防护有效 ✅<br>" +
            "· 文件完整落地且杀软无告警 → 防护失效，需要整改 ⚠️<br><br>" +
            "<span style='font-size:12px;color:#999'>本操作会记入审计日志。建议先与客户 IT 打好招呼，避免 SOC 误判为真实事件。</span>",
        icon: "info",
        showCancelButton: true,
        confirmButtonText: "下载测试文件",
        confirmButtonColor: BrandTheme.primary,
        cancelButtonText: "取消"
    }).then(function (result) {
        if (!result.value) return;
        fetch("/api/eicar/download", { headers: { "Authorization": "Bearer " + user.api_key } })
            .then(function (r) { if (!r.ok) throw new Error("下载失败"); return r.blob(); })
            .then(function (blob) {
                var a = document.createElement("a");
                a.href = URL.createObjectURL(blob);
                a.download = "eicar_test.txt";
                a.click();
                URL.revokeObjectURL(a.href);
            })
            .catch(function () { Swal.fire("下载失败", "请重试", "error"); });
    });
}

// 发信通道健康检查：SPF/DMARC/MX/PTR/RBL 的 DNS 诊断（只读）
function checkHealth(idx) {
    var profile = profiles[idx]
    Swal.fire({
        title: "发信健康检查",
        html: '<div style="text-align:left;"><i class="fas fa-spinner fa-spin"></i> 正在查询 DNS（SPF/DMARC/MX/PTR/RBL），最多约 15 秒…</div>',
        showConfirmButton: false,
        allowOutsideClick: false
    })
    api.SMTPId.health(profile.id)
        .success(function (resp) {
            var r = resp.data || {}
            var items = r.items || []
            var gradeColor = { "优": "#4CAF50", "良": "#8BC34A", "中": "#FFB300", "差": "#E53935" }[r.grade] || "#8C8C8C"
            var statusMeta = {
                pass: { icon: "fa-circle-check", color: "#4CAF50", label: "通过" },
                warn: { icon: "fa-triangle-exclamation", color: "#FFB300", label: "注意" },
                fail: { icon: "fa-circle-xmark", color: "#E53935", label: "未通过" },
                info: { icon: "fa-circle-info", color: "#06B6D4", label: "说明" }
            }
            var html = '<div style="text-align:left;">'
            html += '<div style="text-align:center;margin-bottom:12px;">'
            html += '<span style="font-size:30px;font-weight:700;color:' + gradeColor + ';">' + escapeHtml(String(r.score || 0)) + ' 分</span>'
            html += '<span style="margin-left:10px;font-size:15px;color:' + gradeColor + ';">（' + escapeHtml(r.grade || "--") + '）</span>'
            html += '<div style="font-size:12px;color:var(--text-muted);margin-top:2px;">发件域 ' + escapeHtml(r.from_domain || "--") + ' · 发信主机 ' + escapeHtml(r.smtp_host || "--") + '</div>'
            html += '</div>'
            $.each(items, function (i, item) {
                var meta = statusMeta[item.status] || statusMeta.info
                html += '<div style="border:1px solid var(--border-color);border-radius:8px;padding:8px 12px;margin-bottom:8px;">'
                html += '<div style="display:flex;justify-content:space-between;align-items:center;">'
                html += '<span style="font-weight:600;font-size:13px;"><i class="fas ' + meta.icon + '" style="color:' + meta.color + ';margin-right:6px;"></i>' + escapeHtml(item.name) + '</span>'
                html += '<span style="font-size:12px;color:' + meta.color + ';font-weight:600;">' + meta.label + '</span>'
                html += '</div>'
                if (item.detail) {
                    html += '<div style="font-size:12px;color:var(--text-secondary);margin-top:4px;word-break:break-all;">' + escapeHtml(item.detail) + '</div>'
                }
                if (item.suggestion) {
                    html += '<div style="font-size:12px;color:#FFB300;margin-top:4px;"><i class="fas fa-lightbulb" style="margin-right:4px;"></i>' + escapeHtml(item.suggestion) + '</div>'
                }
                html += '</div>'
            })
            html += '<div style="font-size:11px;color:var(--text-muted);margin-top:4px;">* 检查基于公网 DNS 视角，不含 DKIM 私钥签名与实际入箱测试；建议配合「发送测试邮件」综合判断。</div>'
            html += '</div>'
            Swal.fire({
                title: "发信健康检查 - " + escapeHtml(profile.name),
                html: html,
                width: 640,
                confirmButtonText: "知道了",
                confirmButtonColor: BrandTheme.primary
            })
        })
        .error(function (data) {
            Swal.fire({
                title: "检查失败",
                text: (data.responseJSON && data.responseJSON.message) || "无法完成 DNS 健康检查",
                type: "error",
                confirmButtonColor: BrandTheme.primary
            })
        })
}


var deleteProfile = function (idx) {
    Swal.fire({
        title: "确认删除？",
        text: "此操作将删除该发件配置，且无法撤销！",
        type: "warning",
        animation: false,
        showCancelButton: true,
        confirmButtonText: "删除 " + escapeHtml(profiles[idx].name),
        confirmButtonColor: BrandTheme.primary,
        reverseButtons: true,
        allowOutsideClick: false,
        preConfirm: function () {
            return new Promise(function (resolve, reject) {
                api.SMTPId.delete(profiles[idx].id)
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
                '发件配置已删除！',
                '该发件配置已被删除！',
                'success'
            ).then(function () {
                location.reload()
            });
        }
    })
}

function edit(idx) {
    headers = $("#headersTable").dataTable({
        destroy: true, // Destroy any other instantiated table - http://datatables.net/manual/tech-notes/3#destroy
        columnDefs: [{
            orderable: false,
            targets: "no-sort"
        }]
    })

    $("#modalSubmit").unbind('click').click(function () {
        save(idx)
    })
    var profile = {}
    if (idx != -1) {
        $("#profileModalLabel").text("编辑发件配置")
        profile = profiles[idx]
        $("#name").val(profile.name)
        $("#interface_type").val(profile.interface_type)
        $("#from").val(profile.from_address)
        $("#host").val(profile.host)
        $("#username").val(profile.username)
        $("#password").val(profile.password)
        $("#ignore_cert_errors").prop("checked", profile.ignore_cert_errors)
        $.each(profile.headers, function (i, record) {
            addCustomHeader(record.key, record.value)
        });
    } else {
        $("#profileModalLabel").text("新建发件配置")
    }
}

function copy(idx) {
    $("#modalSubmit").unbind('click').click(function () {
        save(-1)
    })
    var profile = {}
    profile = profiles[idx]
    $("#name").val("副本 - " + profile.name)
    $("#interface_type").val(profile.interface_type)
    $("#from").val(profile.from_address)
    $("#host").val(profile.host)
    $("#username").val(profile.username)
    $("#password").val(profile.password)
    $("#ignore_cert_errors").prop("checked", profile.ignore_cert_errors)
}

function load() {
    $("#profileTable").hide()
    $("#emptyMessage").hide()
    $("#loading").show()
    api.SMTP.get()
        .success(function (ss) {
            profiles = ss
            $("#loading").hide()
            if (profiles.length > 0) {
                $("#profileTable").show()
                profileTable = $("#profileTable").DataTable({
                    destroy: true,

                    columnDefs: [{
                        orderable: false,
                        targets: "no-sort"
                    }, {
                        width: "35%",
                        targets: 0
                    }, {
                        width: "20%",
                        targets: 1
                    }, {
                        width: "25%",
                        targets: 2
                    }, {
                        width: "20%",
                        targets: 3
                    }]
                });
                profileTable.clear()
                profileRows = []
                $.each(profiles, function (i, profile) {
                    profileRows.push([
                        escapeHtml(profile.name),
                        profile.interface_type,
                        moment(profile.modified_date).format('YYYY-MM-DD HH:mm:ss'),
                        "<div class='pull-right'><span data-toggle='modal' data-backdrop='static' data-target='#modal'><button class='btn btn-primary' data-toggle='tooltip' data-placement='left' title='编辑配置' onclick='edit(" + i + ")'>\
                    <i class='fas fa-pencil'></i>\
                    </button></span>\
		    <span data-toggle='modal' data-target='#modal'><button class='btn btn-primary' data-toggle='tooltip' data-placement='left' title='复制配置' onclick='copy(" + i + ")'>\
                    <i class='fas fa-copy'></i>\
                    </button></span>\
                    <button class='btn btn-success' data-toggle='tooltip' data-placement='left' title='发信健康检查（SPF/DMARC/MX/PTR/RBL）' onclick='checkHealth(" + i + ")'>\
                    <i class='fas fa-heart-pulse'></i>\
                    </button>\
                    <button class='btn btn-danger' data-toggle='tooltip' data-placement='left' title='删除配置' onclick='deleteProfile(" + i + ")'>\
                    <i class='fas fa-trash-can'></i>\
                    </button></div>"
                    ])
                })
                profileTable.rows.add(profileRows).draw()
                $('[data-toggle="tooltip"]').tooltip()
            } else {
                $("#emptyMessage").show()
            }
        })
        .error(function () {
            $("#loading").hide()
            errorFlash("获取发件配置失败")
        })
}

function addCustomHeader(header, value) {
    // Create new data row.
    var newRow = [
        escapeHtml(header),
        escapeHtml(value),
        '<span style="cursor:pointer;"><i class="fas fa-trash-can"></i></span>'
    ];

    // Check table to see if header already exists.
    var headersTable = headers.DataTable();
    var existingRowIndex = headersTable
        .column(0) // Email column has index of 2
        .data()
        .indexOf(escapeHtml(header));

    // Update or add new row as necessary.
    if (existingRowIndex >= 0) {
        headersTable
            .row(existingRowIndex, {
                order: "index"
            })
            .data(newRow);
    } else {
        headersTable.row.add(newRow);
    }
    headersTable.draw();
}

$(document).ready(function () {
    // Setup multiple modals
    // Code based on http://miles-by-motorcycle.com/static/bootstrap-modal/index.html
    $('.modal').on('hidden.bs.modal', function (event) {
        $(this).removeClass('fv-modal-stack');
        $('body').data('fv_open_modals', $('body').data('fv_open_modals') - 1);
    });
    $('.modal').on('shown.bs.modal', function (event) {
        // Keep track of the number of open modals
        if (typeof ($('body').data('fv_open_modals')) == 'undefined') {
            $('body').data('fv_open_modals', 0);
        }
        // if the z-index of this modal has been set, ignore.
        if ($(this).hasClass('fv-modal-stack')) {
            return;
        }
        $(this).addClass('fv-modal-stack');
        // Increment the number of open modals
        $('body').data('fv_open_modals', $('body').data('fv_open_modals') + 1);
        // Setup the appropriate z-index
        $(this).css('z-index', 1040 + (10 * $('body').data('fv_open_modals')));
        $('.modal-backdrop').not('.fv-modal-stack').css('z-index', 1039 + (10 * $('body').data('fv_open_modals')));
        $('.modal-backdrop').not('fv-modal-stack').addClass('fv-modal-stack');
    });
    $.fn.modal.Constructor.prototype.enforceFocus = function () {
        $(document)
            .off('focusin.bs.modal') // guard against infinite focus loop
            .on('focusin.bs.modal', $.proxy(function (e) {
                if (
                    this.$element[0] !== e.target && !this.$element.has(e.target).length
                    // CKEditor compatibility fix start.
                    &&
                    !$(e.target).closest('.cke_dialog, .cke').length
                    // CKEditor compatibility fix end.
                ) {
                    this.$element.trigger('focus');
                }
            }, this));
    };
    // Scrollbar fix - https://stackoverflow.com/questions/19305821/multiple-modals-overlay
    $(document).on('hidden.bs.modal', '.modal', function () {
        $('.modal:visible').length && $(document.body).addClass('modal-open');
    });
    $('#modal').on('hidden.bs.modal', function (event) {
        dismiss()
    });
    $("#sendTestEmailModal").on("hidden.bs.modal", function (event) {
        dismissSendTestEmailModal()
    })
    // Code to deal with custom email headers
    $("#addCustomHeader").on('click', function () {
        headerKey = $("#headerKey").val();
        headerValue = $("#headerValue").val();

        if (headerKey == "" || headerValue == "") {
            return false;
        }
        addCustomHeader(headerKey, headerValue);
        // Reset user input.
        $("#headerKey").val('');
        $("#headerValue").val('');
        $("#headerKey").focus();
        return false;
    });
    // Handle Deletion
    $("#headersTable").on("click", "span>i.fas.fa-trash-can", function () {
        headers.DataTable()
            .row($(this).parents('tr'))
            .remove()
            .draw();
    });
    load()
})
