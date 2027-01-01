$(document).ready(function () {
    $('[data-toggle="tooltip"]').tooltip();
    $("#apiResetForm").submit(function (e) {
        api.reset()
            .success(function (response) {
                user.api_key = response.data
                successFlash(response.message)
                $("#api_key").val(user.api_key)
            })
            .error(function (data) {
                errorFlash(data.message)
            })
        return false
    })
    $("#settingsForm").submit(function (e) {
        $.post("/settings", $(this).serialize())
            .done(function (data) {
                successFlash(data.message)
            })
            .fail(function (data) {
                errorFlash(data.responseJSON.message)
            })
        return false
    })
    //$("#imapForm").submit(function (e) {
    $("#savesettings").click(function() {
        var imapSettings = {}
        imapSettings.host = $("#imaphost").val()
        imapSettings.port = $("#imapport").val()
        imapSettings.username = $("#imapusername").val()
        imapSettings.password = $("#imappassword").val()
        imapSettings.enabled = $('#use_imap').prop('checked')
        imapSettings.tls = $('#use_tls').prop('checked')

        //Advanced settings
        imapSettings.folder = $("#folder").val()
        imapSettings.imap_freq = $("#imapfreq").val()
        imapSettings.restrict_domain = $("#restrictdomain").val()
        imapSettings.ignore_cert_errors = $('#ignorecerterrors').prop('checked')
        imapSettings.delete_reported_campaign_email = $('#deletecampaign').prop('checked')

        //To avoid unmarshalling error in controllers/api/imap.go. It would fail gracefully, but with a generic error.
        if (imapSettings.host == ""){
            errorFlash("未指定 IMAP 主机地址")
            document.body.scrollTop = 0;
            document.documentElement.scrollTop = 0;
            return false
        }
        if (imapSettings.port == ""){
            errorFlash("未指定 IMAP 端口")
            document.body.scrollTop = 0;
            document.documentElement.scrollTop = 0;
            return false
        }
        if (isNaN(imapSettings.port) || imapSettings.port <1 || imapSettings.port > 65535  ){
            errorFlash("无效的 IMAP 端口")
            document.body.scrollTop = 0;
            document.documentElement.scrollTop = 0;
            return false
        }
        if (imapSettings.imap_freq == ""){
            imapSettings.imap_freq = "60"
        }

        api.IMAP.post(imapSettings).done(function (data) {
                if (data.success == true) {
                    successFlashFade("IMAP 设置更新成功。", 2)
                } else {
                    errorFlash("无法更新 IMAP 设置。")
                }
            })
            .success(function (data){
                loadIMAPSettings()
            })
            .fail(function (data) {
                errorFlash(data.responseJSON.message)
            })
            .always(function (data){
                document.body.scrollTop = 0;
                document.documentElement.scrollTop = 0;
            })

        return false
    })

    $("#validateimap").click(function() {

        // Query validate imap server endpoint
        var server = {}
        server.host = $("#imaphost").val()
        server.port = $("#imapport").val()
        server.username = $("#imapusername").val()
        server.password = $("#imappassword").val()
        server.tls = $('#use_tls').prop('checked')
        server.ignore_cert_errors = $('#ignorecerterrors').prop('checked')

        //To avoid unmarshalling error in controllers/api/imap.go. It would fail gracefully, but with a generic error.
        if (server.host == ""){
            errorFlash("未指定 IMAP 主机地址")
            document.body.scrollTop = 0;
            document.documentElement.scrollTop = 0;
            return false
        }
        if (server.port == ""){
            errorFlash("未指定 IMAP 端口")
            document.body.scrollTop = 0;
            document.documentElement.scrollTop = 0;
            return false
        }
        if (isNaN(server.port) || server.port <1 || server.port > 65535  ){
            errorFlash("无效的 IMAP 端口")
            document.body.scrollTop = 0;
            document.documentElement.scrollTop = 0;
            return false
        }

        var oldHTML = $("#validateimap").html();
        // Disable inputs and change button text
        $("#imaphost").attr("disabled", true);
        $("#imapport").attr("disabled", true);
        $("#imapusername").attr("disabled", true);
        $("#imappassword").attr("disabled", true);
        $("#use_imap").attr("disabled", true);
        $("#use_tls").attr("disabled", true);
        $('#ignorecerterrors').attr("disabled", true);
        $("#folder").attr("disabled", true);
        $("#restrictdomain").attr("disabled", true);
        $('#deletecampaign').attr("disabled", true);
        $('#lastlogin').attr("disabled", true);
        $('#imapfreq').attr("disabled", true);
        $("#validateimap").attr("disabled", true);
        $("#validateimap").html("<i class='fas fa-circle-o-notch fa-spin'></i> 测试中...");

        api.IMAP.validate(server).done(function(data) {
            if (data.success == true) {
                Swal.fire({
                    title: "成功",
                    html: "已成功登录到 <b>" + escapeHtml($("#imaphost").val()) + "</b>",
                    type: "success",
                })
            } else {
                Swal.fire({
                    title: "失败！",
                    html: "无法登录到 <b>" + escapeHtml($("#imaphost").val()) + "</b>。",
                    type: "error",
                    showCancelButton: true,
                    cancelButtonText: "关闭",
                    confirmButtonText: "详细信息",
                    confirmButtonColor: BrandTheme.primary,
                    allowOutsideClick: false,
                }).then(function(result) {
                    if (result.value) {
                        Swal.fire({
                            title: "错误信息：",
                            text: data.message,
                        })
                    }
                  })
            }

          })
          .fail(function() {
            Swal.fire({
                title: "失败！",
                text: "发生意外错误。",
                type: "error",
            })
          })
          .always(function() {
            //Re-enable inputs and change button text
            $("#imaphost").attr("disabled", false);
            $("#imapport").attr("disabled", false);
            $("#imapusername").attr("disabled", false);
            $("#imappassword").attr("disabled", false);
            $("#use_imap").attr("disabled", false);
            $("#use_tls").attr("disabled", false);
            $('#ignorecerterrors').attr("disabled", false);
            $("#folder").attr("disabled", false);
            $("#restrictdomain").attr("disabled", false);
            $('#deletecampaign').attr("disabled", false);
            $('#lastlogin').attr("disabled", false);
            $('#imapfreq').attr("disabled", false);
            $("#validateimap").attr("disabled", false);
            $("#validateimap").html(oldHTML);

          });

      }); //end testclick

    $("#reporttab").click(function() {
        loadIMAPSettings()
    })

    $("#advanced").click(function() {
        $("#advancedarea").toggle();
    })

    function loadIMAPSettings(){
        api.IMAP.get()
        .success(function (imap) {
            if (imap.length == 0){
                $('#lastlogindiv').hide()
            } else {
                imap = imap[0]
                if (imap.enabled == false){
                    $('#lastlogindiv').hide()
                } else {
                    $('#lastlogindiv').show()
                }
                $("#imapusername").val(imap.username)
                $("#imaphost").val(imap.host)
                $("#imapport").val(imap.port)
                $("#imappassword").val(imap.password)
                $('#use_tls').prop('checked', imap.tls)
                $('#ignorecerterrors').prop('checked', imap.ignore_cert_errors)
                $('#use_imap').prop('checked', imap.enabled)
                $("#folder").val(imap.folder)
                $("#restrictdomain").val(imap.restrict_domain)
                $('#deletecampaign').prop('checked', imap.delete_reported_campaign_email)
                $('#lastloginraw').val(imap.last_login)
                $('#lastlogin').val(moment.utc(imap.last_login).local().format('YYYY-MM-DD HH:mm:ss'))
                $('#imapfreq').val(imap.imap_freq)
            }

        })
        .error(function () {
            errorFlash("获取 IMAP 设置失败")
        })
    }

    loadIMAPSettings()

    // AI Config
    function loadAIConfig() {
        api.ai.config()
            .success(function(resp) {
                var d = resp.data
                if (d.api_key_set) {
                    $("#ai_key_status").text("当前已配置: " + d.api_key_preview)
                } else {
                    $("#ai_key_status").text("未配置 API Key")
                }
                $("#ai_model").val(d.model || '')
                $("#ai_base_url").val(d.base_url || '')
                $("#ai_max_tokens").val(d.max_tokens || 2048)
                if (d.enabled) {
                    $("#aiStatusBadge").html('<span class="label label-success"><i class="fas fa-check"></i> AI 已启用 — ' + (d.model || '未知模型') + '</span>')
                } else {
                    $("#aiStatusBadge").html('<span class="label label-default"><i class="fas fa-times"></i> AI 未启用</span>')
                }
            })
    }

    $("#aiConfigForm").submit(function(e) {
        e.preventDefault()
        var data = {
            api_key: $("#ai_api_key").val(),
            model: $("#ai_model").val(),
            base_url: $("#ai_base_url").val(),
            max_tokens: parseInt($("#ai_max_tokens").val()) || 2048
        }
        // If API key field is empty, don't send it (keep existing)
        if (!data.api_key) {
            delete data.api_key
        }
        api.ai.update_config(data)
            .success(function(resp) {
                successFlash(resp.message || "AI 配置已更新")
                $("#ai_api_key").val('')
                loadAIConfig()
            })
            .error(function(resp) {
                errorFlash(resp.responseJSON ? resp.responseJSON.message : "更新失败")
            })
    })

    $("#aiTestBtn").click(function() {
        var btn = $(this)
        btn.prop('disabled', true).html('<i class="fas fa-spinner fa-spin"></i> 测试中...')
        api.ai.status()
            .success(function(resp) {
                if (resp.data.enabled) {
                    Swal.fire('连接成功', 'AI 服务已启用，模型: ' + ($("#ai_model").val() || '默认'), 'success')
                } else {
                    Swal.fire('未启用', '请先配置 API Key 并保存', 'warning')
                }
            })
            .error(function() {
                Swal.fire('连接失败', '无法获取 AI 状态', 'error')
            })
            .always(function() {
                btn.prop('disabled', false).html('<i class="fas fa-vial"></i> 测试连接')
            })
    })

    loadAIConfig()
})

// ===== TOTP 双因素认证 =====
function totpApi(path, data) {
    return $.ajax({
        url: "/api/totp/" + path, method: "POST",
        contentType: "application/json",
        headers: { "Authorization": "Bearer " + user.api_key },
        data: data ? JSON.stringify(data) : "{}"
    });
}
function refreshTotpState() {
    $.ajax({
        url: "/api/totp/status", headers: { "Authorization": "Bearer " + user.api_key }
    }).done(function (r) {
        var on = r && r.success && r.data && r.data.enabled;
        $("#totpState").html(on
            ? '<span style="color:#52C41A;font-weight:700;">已启用</span>'
            : '<span style="color:var(--text-muted);">未启用</span>');
        $("#totpSetupBtn").html(on ? '<i class="fas fa-shield-halved"></i> 关闭双因素' : '<i class="fas fa-shield-halved"></i> 绑定动态口令');
        $("#totpSetupBtn").data("on", on);
    });
}
$(document).on("click", "#totpSetupBtn", function () {
    var on = $(this).data("on");
    if (on) {
        // 关闭：输入当前动态口令
        Swal.fire({
            title: "关闭双因素认证",
            html: "输入当前有效的 6 位动态口令以确认关闭：<input id='totpOffCode' class='form-control' style='margin-top:8px;letter-spacing:4px;' maxlength='6' inputmode='numeric'>",
            showCancelButton: true, confirmButtonText: "确认关闭", confirmButtonColor: BrandTheme.primary, cancelButtonText: "取消"
        }).then(function (r) {
            if (!r.value) return;
            totpApi("disable", { code: $("#totpOffCode").val() }).done(function (resp) {
                Swal.fire(resp.success ? "已关闭" : "失败", resp.message || "", resp.success ? "success" : "error");
                refreshTotpState();
            });
        });
        return;
    }
    // 绑定：生成密钥 → 展示 → 验证
    totpApi("setup").done(function (resp) {
        if (!resp.success) { Swal.fire("失败", resp.message, "error"); return; }
        var d = resp.data;
        // 二维码内容为标准 otpauth:// URI（Google/Microsoft Authenticator 直接扫码添加）
        var qrSvg = "";
        try {
            var qr = qrcode(0, "M");
            qr.addData(d.auth_uri);
            qr.make();
            qrSvg = qr.createSvgTag({ cellSize: 4, margin: 2 });
        } catch (e) { qrSvg = ""; }
        Swal.fire({
            title: "绑定动态口令",
            html: "<div style='text-align:center;font-size:13px;line-height:1.9'>" +
                (qrSvg
                    ? "<div style='display:inline-block;background:#fff;padding:10px;border-radius:8px;'>" + qrSvg + "</div><br>" +
                      "<span style='color:#999;font-size:12px;'>打开验证器 App（Google / Microsoft Authenticator 等）扫码添加</span><br>"
                    : "") +
                "<details style='text-align:left;margin-top:8px;'><summary style='color:#999;font-size:12px;cursor:pointer;'>无法扫码？手动输入密钥</summary>" +
                "<code style='display:block;background:var(--bg-tertiary);padding:8px 12px;border-radius:6px;font-size:13px;letter-spacing:1px;user-select:all;margin-top:4px;'>" + d.secret + "</code></details>" +
                "<div style='text-align:left;margin-top:8px;'>输入 App 显示的 6 位动态口令完成绑定：" +
                "<input id='totpOnCode' class='form-control' style='margin-top:6px;letter-spacing:4px;' maxlength='6' inputmode='numeric' placeholder='6 位动态口令'></div></div>",
            showCancelButton: true, confirmButtonText: "验证并启用", confirmButtonColor: BrandTheme.primary, cancelButtonText: "取消"
        }).then(function (r) {
            if (!r.value) return;
            totpApi("enable", { code: $("#totpOnCode").val() }).done(function (resp2) {
                Swal.fire(resp2.success ? "绑定成功" : "失败", resp2.message || "", resp2.success ? "success" : "error");
                refreshTotpState();
            });
        });
    });
});
$(document).ready(refreshTotpState);
