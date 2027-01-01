let webhooks = [];

const dismiss = () => {
    $("#wh_type").val("generic").trigger("change");
    $("#name").val("");
    $("#url").val("");
    $("#secret").val("");
    $("#is_active").prop("checked", false);
    $("#flashes").empty();
};

const saveWebhook = (id) => {
    let wh = {
        type: $("#wh_type").val(),
        name: $("#name").val(),
        url: $("#url").val(),
        secret: $("#secret").val(),
        is_active: $("#is_active").is(":checked"),
    };
    if (id != -1) {
        wh.id = parseInt(id);
        api.webhookId.put(wh)
            .success(function(data) {
                dismiss();
                load();
                $("#modal").modal("hide");
                successFlash(`Webhook "${escapeHtml(wh.name)}" 更新成功！`);
            })
            .error(function(data) {
                modalError(data.responseJSON.message)
            })
    } else {
        api.webhooks.post(wh)
            .success(function(data) {
                load();
                dismiss();
                $("#modal").modal("hide");
                successFlash(`Webhook "${escapeHtml(wh.name)}" 创建成功！`);
            })
            .error(function(data) {
                modalError(data.responseJSON.message)
            })
    }
};

const load = () => {
    $("#webhookTable").hide();
    $("#loading").show();
    api.webhooks.get()
        .success((whs) => {
            webhooks = whs;
            $("#loading").hide()
            if (webhooks.length > 0) {
                $("#webhookTable").show()
                let webhookTable = $("#webhookTable").DataTable({
                    destroy: true,

                    columnDefs: [{
                        orderable: false,
                        targets: "no-sort"
                    }, {
                        width: "10%",
                        targets: 0
                    }, {
                        width: "20%",
                        targets: 1
                    }, {
                        width: "40%",
                        targets: 2
                    }, {
                        width: "10%",
                        targets: 3
                    }, {
                        width: "20%",
                        targets: 4
                    }]
                });
                webhookTable.clear();
                $.each(webhooks, (i, webhook) => {
                    let typeLabel = "";
                    switch (webhook.type) {
                        case "dingtalk":
                            typeLabel = '<span class="label label-primary">钉钉</span>';
                            break;
                        case "wechat":
                            typeLabel = '<span class="label label-success">企业微信</span>';
                            break;
                        default:
                            typeLabel = '<span class="label label-default">通用</span>';
                    }
                    webhookTable.row.add([
                        typeLabel,
                        escapeHtml(webhook.name),
                        escapeHtml(webhook.url),
                        webhook.is_active
                            ? '<span class="label label-success">已启用</span>'
                            : '<span class="label label-default">已禁用</span>',
                        `
                          <div class="pull-right">
                            <button class="btn btn-primary ping_button" data-webhook-id="${webhook.id}">
                              测试
                            </button>
                            <button class="btn btn-primary edit_button" data-toggle="modal" data-backdrop="static" data-target="#modal" data-webhook-id="${webhook.id}">
                              <i class="fas fa-pencil"></i>
                            </button>
                            <button class="btn btn-danger delete_button" data-webhook-id="${webhook.id}">
                              <i class="fas fa-trash-can"></i>
                            </button>
                          </div>
                        `
                    ]).draw()
                })
            } else {
                $("#emptyMessage").show()
            }
        })
        .error(() => {
            errorFlash("获取 Webhook 列表失败")
        })
};

const editWebhook = (id) => {
    $("#modalSubmit").unbind("click").click(() => {
        saveWebhook(id);
    });
    if (id !== -1) {
        $("#webhookModalLabel").text("编辑 Webhook")
        api.webhookId.get(id)
          .success(function(wh) {
              $("#wh_type").val(wh.type || "generic").trigger("change");
              $("#name").val(wh.name);
              $("#url").val(wh.url);
              $("#secret").val(wh.secret);
              $("#is_active").prop("checked", wh.is_active);
          })
          .error(function () {
              errorFlash("获取 Webhook 信息失败")
          });
    } else {
        $("#webhookModalLabel").text("新建 Webhook")
    }
};

const deleteWebhook = (id) => {
    var wh = webhooks.find(x => x.id == id);
    if (!wh) {
        return;
    }
    Swal.fire({
        title: "确认删除？",
        text: `此操作将删除 Webhook '${escapeHtml(wh.name)}'`,
        type: "warning",
        animation: false,
        showCancelButton: true,
        confirmButtonText: "删除",
        confirmButtonColor: BrandTheme.primary,
        reverseButtons: true,
        allowOutsideClick: false,
        preConfirm: function () {
            return new Promise((resolve, reject) => {
                api.webhookId.delete(id)
                    .success((msg) => {
                        resolve()
                    })
                    .error((data) => {
                        reject(data.responseJSON.message)
                    })
            })
            .catch(error => {
                Swal.showValidationMessage(error)
              })
        }
    }).then(function(result) {
        if (result.value) {
            Swal.fire(
                "Webhook 已删除！",
                `该 Webhook 已被删除！`,
                "success"
            ).then(function() {
                location.reload();
            });
        }
    })
};

const pingUrl = (btn, whId) => {
    dismiss();
    btn.disabled = true;
    api.webhookId.ping(whId)
        .success(function(wh) {
            btn.disabled = false;
            successFlash(`Webhook "${escapeHtml(wh.name)}" 测试成功。`);
        })
        .error(function(data) {
            btn.disabled = false;
            var wh = webhooks.find(x => x.id == whId);
            if (!wh) {
                return
            }
            errorFlash(`Webhook "${escapeHtml(wh.name)}" 测试失败："${escapeHtml(data.responseJSON.message)}"`)
        });
};

$(document).ready(function() {
    load();
    $("#wh_type").change(function() {
        var type = $(this).val();
        switch (type) {
            case "dingtalk":
                $("#url").attr("placeholder", "https://oapi.dingtalk.com/robot/send?access_token=...");
                $("#secret-group").show();
                $("#secret-label").text("加签密钥（可选）：");
                $("#secret").attr("placeholder", "安全设置中的加签密钥");
                $("#secret").prop("required", false);
                break;
            case "wechat":
                $("#url").attr("placeholder", "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=...");
                $("#secret-group").hide();
                $("#secret").prop("required", false);
                break;
            default:
                $("#url").attr("placeholder", "https://example.com/webhook");
                $("#secret-group").show();
                $("#secret-label").text("密钥：");
                $("#secret").attr("placeholder", "密钥");
                $("#secret").prop("required", true);
        }
    });
    $("#modal").on("hide.bs.modal", function() {
        dismiss();
    });
    $("#new_button").on("click", function() {
        editWebhook(-1);
    });
    $("#webhookTable").on("click", ".edit_button", function(e) {
        editWebhook($(this).attr("data-webhook-id"));
    });
    $("#webhookTable").on("click", ".delete_button", function(e) {
        deleteWebhook($(this).attr("data-webhook-id"));
    });
    $("#webhookTable").on("click", ".ping_button", function(e) {
        pingUrl(e.currentTarget, e.currentTarget.dataset.webhookId);
    });
});
