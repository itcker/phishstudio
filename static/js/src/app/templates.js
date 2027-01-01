var templates = []
var icons = {
    "application/vnd.ms-excel": "fa-file-excel-o",
    "text/plain": "fa-file-text-o",
    "image/gif": "fa-file-image-o",
    "image/png": "fa-file-image-o",
    "application/pdf": "fa-file-pdf-o",
    "application/x-zip-compressed": "fa-file-archive-o",
    "application/x-gzip": "fa-file-archive-o",
    "application/vnd.openxmlformats-officedocument.presentationml.presentation": "fa-file-powerpoint-o",
    "application/vnd.openxmlformats-officedocument.wordprocessingml.document": "fa-file-word-o",
    "application/octet-stream": "fa-file-o",
    "application/x-msdownload": "fa-file-o"
}

// 清理 AI 生成的 HTML 中非标准的 {{ }} 模板语法
function sanitizeTemplate(html) {
    // 允许的 Gophish 模板变量
    var allowed = [
        '\\{\\{\\.URL\\}\\}',
        '\\{\\{\\.Tracker\\}\\}',
        '\\{\\{\\.TrackingURL\\}\\}',
        '\\{\\{\\.TrackingUrl\\}\\}',
        '\\{\\{\\.RId\\}\\}',
        '\\{\\{\\.FirstName\\}\\}',
        '\\{\\{\\.LastName\\}\\}',
        '\\{\\{\\.Email\\}\\}',
        '\\{\\{\\.Position\\}\\}',
        '\\{\\{\\.From\\}\\}',
        '\\{\\{\\.BaseURL\\}\\}'
    ];
    // 先把允许的变量替换为占位符
    var placeholders = [];
    for (var i = 0; i < allowed.length; i++) {
        var re = new RegExp(allowed[i], 'g');
        html = html.replace(re, function(match) {
            var ph = '___GOPHISH_VAR_' + placeholders.length + '___';
            placeholders.push(match);
            return ph;
        });
    }
    // 转义剩余的 {{ }} 为 { { } } 防止 Go 模板解析错误
    html = html.replace(/\{\{/g, '{ {').replace(/\}\}/g, '} }');
    // 还原允许的变量
    for (var j = 0; j < placeholders.length; j++) {
        html = html.replace('___GOPHISH_VAR_' + j + '___', placeholders[j]);
    }
    return html;
}

// Save attempts to POST to /templates/
function save(idx) {
    var template = {
        attachments: []
    }
    template.name = $("#name").val()
    template.subject = $("#subject").val()
    template.envelope_sender = $("#envelope-sender").val()
    template.html = CKEDITOR.instances["html_editor"].getData();
    // 清理非标准模板语法
    template.html = sanitizeTemplate(template.html);
    // Fix the URL Scheme added by CKEditor (until we can remove it from the plugin)
    template.html = template.html.replace(/https?:\/\/{{\.URL}}/gi, "{{.URL}}")
    // If the "Add Tracker Image" checkbox is checked, add the tracker
    if ($("#use_tracker_checkbox").prop("checked")) {
        if (template.html.indexOf("{{.Tracker}}") == -1 &&
            template.html.indexOf("{{.TrackingUrl}}") == -1) {
            template.html = template.html.replace("</body>", "{{.Tracker}}</body>")
        }
    } else {
        // Otherwise, remove the tracker
        template.html = template.html.replace("{{.Tracker}}</body>", "</body>")
    }
    template.text = $("#text_editor").val()
    // Add the attachments
    $.each($("#attachmentsTable").DataTable().rows().data(), function (i, target) {
        template.attachments.push({
            name: unescapeHtml(target[1]),
            content: target[3],
            type: target[4],
        })
    })

    if (idx != -1) {
        template.id = templates[idx].id
        api.templateId.put(template)
            .success(function (data) {
                successFlash("邮件模板编辑成功！")
                load()
                dismiss()
            })
            .error(function (data) {
                modalError(data.responseJSON.message)
            })
    } else {
        // Submit the template
        api.templates.post(template)
            .success(function (data) {
                successFlash("邮件模板添加成功！")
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
    $("#attachmentsTable").dataTable().DataTable().clear().draw()
    $("#name").val("")
    $("#subject").val("")
    $("#text_editor").val("")
    $("#html_editor").val("")
    $("#modal").modal('hide')
}

var deleteTemplate = function (idx) {
    Swal.fire({
        title: "确认删除？",
        text: "此操作将删除该邮件模板，且无法撤销！",
        type: "warning",
        animation: false,
        showCancelButton: true,
        confirmButtonText: "删除 " + escapeHtml(templates[idx].name),
        confirmButtonColor: BrandTheme.primary,
        reverseButtons: true,
        allowOutsideClick: false,
        preConfirm: function () {
            return new Promise(function (resolve, reject) {
                api.templateId.delete(templates[idx].id)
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
                '该邮件模板已被删除！',
                'success'
            ).then(function () {
                location.reload()
            });
        }
    })
}


function attach(files) {
    attachmentsTable = $("#attachmentsTable").DataTable({
        destroy: true,
        "order": [
            [1, "asc"]
        ],
        columnDefs: [{
            orderable: false,
            targets: "no-sort"
        }, {
            sClass: "datatable_hidden",
            targets: [3, 4]
        }]
    });
    $.each(files, function (i, file) {
        var reader = new FileReader();
        /* Make this a datatable */
        reader.onload = function (e) {
            var icon = icons[file.type] || "fa-file-o"
            // Add the record to the modal
            attachmentsTable.row.add([
                '<i class="fa ' + icon + '"></i>',
                escapeHtml(file.name),
                '<span class="remove-row"><i class="fas fa-trash-can"></i></span>',
                reader.result.split(",")[1],
                file.type || "application/octet-stream"
            ]).draw()
        }
        reader.onerror = function (e) {
            console.log(e)
        }
        reader.readAsDataURL(file)
    })
}

// CKEditor 按需加载后注册对话框定制钩子（原为页面加载时同步注册，
// 库懒加载后挪到首次实例化前，标志位防重复绑定）
var ckeditorDialogHookRegistered = false
function registerCKEditorDialogHook() {
    if (ckeditorDialogHookRegistered) return
    ckeditorDialogHookRegistered = true
    CKEDITOR.on('dialogDefinition', function (ev) {
        // Take the dialog name and its definition from the event data.
        var dialogName = ev.data.name;
        var dialogDefinition = ev.data.definition;

        // Check if the definition is from the dialog window you are interested in (the "Link" dialog window).
        if (dialogName == 'link') {
            dialogDefinition.minWidth = 500
            dialogDefinition.minHeight = 100

            // Remove the linkType field
            var infoTab = dialogDefinition.getContents('info');
            infoTab.get('linkType').hidden = true;
        }
    });
}

function edit(idx) {
    $("#modalSubmit").unbind('click').click(function () {
        save(idx)
    })
    $("#attachmentUpload").unbind('click').click(function () {
        this.value = null
    })
    ensureCKEditor(function () {
        registerCKEditorDialogHook()
        $("#html_editor").ckeditor()
        setupAutocomplete(CKEDITOR.instances["html_editor"])
    })
    $("#attachmentsTable").show()
    attachmentsTable = $('#attachmentsTable').DataTable({
        destroy: true,
        "order": [
            [1, "asc"]
        ],
        columnDefs: [{
            orderable: false,
            targets: "no-sort"
        }, {
            sClass: "datatable_hidden",
            targets: [3, 4]
        }]
    });
    var template = {
        attachments: []
    }
    if (idx != -1) {
        $("#templateModalLabel").text("编辑邮件模板")
        template = templates[idx]
        $("#name").val(template.name)
        $("#subject").val(template.subject)
        $("#envelope-sender").val(template.envelope_sender)
        $("#html_editor").val(template.html)
        $("#text_editor").val(template.text)
        attachmentRows = []
        $.each(template.attachments, function (i, file) {
            var icon = icons[file.type] || "fa-file-o"
            // Add the record to the modal
            attachmentRows.push([
                '<i class="fa ' + icon + '"></i>',
                escapeHtml(file.name),
                '<span class="remove-row"><i class="fas fa-trash-can"></i></span>',
                file.content,
                file.type || "application/octet-stream"
            ])
        })
        attachmentsTable.rows.add(attachmentRows).draw()
        if (template.html.indexOf("{{.Tracker}}") != -1) {
            $("#use_tracker_checkbox").prop("checked", true)
        } else {
            $("#use_tracker_checkbox").prop("checked", false)
        }

    } else {
        $("#templateModalLabel").text("新建邮件模板")
    }
    // Handle Deletion
    $("#attachmentsTable").unbind('click').on("click", "span>i.fas.fa-trash-can", function () {
        attachmentsTable.row($(this).parents('tr'))
            .remove()
            .draw();
    })
}

function copy(idx) {
    $("#modalSubmit").unbind('click').click(function () {
        save(-1)
    })
    $("#attachmentUpload").unbind('click').click(function () {
        this.value = null
    })
    ensureCKEditor(function () {
        registerCKEditorDialogHook()
        $("#html_editor").ckeditor()
    })
    $("#attachmentsTable").show()
    attachmentsTable = $('#attachmentsTable').DataTable({
        destroy: true,
        "order": [
            [1, "asc"]
        ],
        columnDefs: [{
            orderable: false,
            targets: "no-sort"
        }, {
            sClass: "datatable_hidden",
            targets: [3, 4]
        }]
    });
    var template = {
        attachments: []
    }
    template = templates[idx]
    $("#name").val("副本 - " + template.name)
    $("#subject").val(template.subject)
    $("#envelope-sender").val(template.envelope_sender)
    $("#html_editor").val(template.html)
    $("#text_editor").val(template.text)
    $.each(template.attachments, function (i, file) {
        var icon = icons[file.type] || "fa-file-o"
        // Add the record to the modal
        attachmentsTable.row.add([
            '<i class="fa ' + icon + '"></i>',
            escapeHtml(file.name),
            '<span class="remove-row"><i class="fas fa-trash-can"></i></span>',
            file.content,
            file.type || "application/octet-stream"
        ]).draw()
    })
    // Handle Deletion
    $("#attachmentsTable").unbind('click').on("click", "span>i.fas.fa-trash-can", function () {
        attachmentsTable.row($(this).parents('tr'))
            .remove()
            .draw();
    })
    if (template.html.indexOf("{{.Tracker}}") != -1) {
        $("#use_tracker_checkbox").prop("checked", true)
    } else {
        $("#use_tracker_checkbox").prop("checked", false)
    }
}

function importEmail() {
    raw = $("#email_content").val()
    convert_links = $("#convert_links_checkbox").prop("checked")
    if (!raw) {
        modalError("未指定导入内容！")
    } else {
        api.import_email({
                content: raw,
                convert_links: convert_links
            })
            .success(function (data) {
                $("#text_editor").val(data.text)
                $("#html_editor").val(data.html)
                $("#subject").val(data.subject)
                // If the HTML is provided, let's open that view in the editor
                if (data.html) {
                    CKEDITOR.instances["html_editor"].setMode('wysiwyg')
                    $('.nav-tabs a[href="#html"]').click()
                }
                $("#importEmailModal").modal("hide")
            })
            .error(function (data) {
                modalError(data.responseJSON.message)
            })
    }
}

function load() {
    $("#templateTable").hide()
    $("#emptyMessage").hide()
    $("#loading").show()
    api.templates.get()
        .success(function (ts) {
            templates = ts
            $("#loading").hide()
            if (templates.length > 0) {
                $("#templateTable").show()
                templateTable = $("#templateTable").DataTable({
                    destroy: true,

                    columnDefs: [{
                        orderable: false,
                        targets: "no-sort"
                    }, {
                        width: "50%",
                        targets: 0
                    }, {
                        width: "30%",
                        targets: 1
                    }, {
                        width: "20%",
                        targets: 2
                    }]
                });
                templateTable.clear()
                templateRows = []
                $.each(templates, function (i, template) {
                    templateRows.push([
                        escapeHtml(template.name),
                        moment(template.modified_date).format('YYYY-MM-DD HH:mm:ss'),
                        "<div class='pull-right'><span data-toggle='modal' data-backdrop='static' data-target='#modal'><button class='btn btn-primary' data-toggle='tooltip' data-placement='left' title='编辑模板' onclick='edit(" + i + ")'>\
                    <i class='fas fa-pencil'></i>\
                    </button></span>\
            <span data-toggle='modal' data-target='#modal'><button class='btn btn-primary' data-toggle='tooltip' data-placement='left' title='复制模板' onclick='copy(" + i + ")'>\
                    <i class='fas fa-copy'></i>\
                    </button></span>\
                    <button class='btn btn-danger' data-toggle='tooltip' data-placement='left' title='删除模板' onclick='deleteTemplate(" + i + ")'>\
                    <i class='fas fa-trash-can'></i>\
                    </button></div>"
                    ])
                })
                templateTable.rows.add(templateRows).draw()
                $('[data-toggle="tooltip"]').tooltip()
            } else {
                $("#emptyMessage").show()
            }
        })
        .error(function () {
            $("#loading").hide()
            errorFlash("获取邮件模板列表失败")
        })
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
    $("#importEmailModal").on('hidden.bs.modal', function (event) {
        $("#email_content").val("")
    })
    // Preset template library events
    $('#presetModal').on('shown.bs.modal', function() {
        if (presetTemplates.length === 0) {
            loadPresetTemplates()
        }
    })
    $('#presetCategories').on('click', 'a', function(e) {
        e.preventDefault()
        $('#presetCategories li').removeClass('active')
        $(this).parent().addClass('active')
        renderPresetCards($(this).data('category'))
    })

    load()

})

// AI Generate Email functions
function aiGenerateEmail() {
    $('#aiGenerateEmailModal').modal('show')
}

function submitAIGenerateEmail() {
    var btn = $('#aiGenEmailSubmit')
    btn.prop('disabled', true).html('<i class="fas fa-spinner fa-spin"></i> 生成中...')

    var data = {
        scenario: $('#ai_scenario').val(),
        target_industry: $('#ai_industry').val(),
        tone: $('#ai_tone').val()
    }

    api.ai.generate_email(data)
        .success(function(resp) {
            var result = resp.data
            $('#subject').val(result.subject || '')
            $('#text_editor').val(result.text || '')
            if (CKEDITOR.instances["html_editor"]) {
                CKEDITOR.instances["html_editor"].setData(result.html || '')
            }
            // 只有包含 @ 的才设为发件人地址，否则留空
            var senderName = result.sender_name || '';
            if (senderName.indexOf('@') !== -1 || senderName.indexOf('<') !== -1) {
                $('#envelope-sender').val(senderName);
            } else {
                $('#envelope-sender').val('');
            }
            // 如果名称为空，用主题作为默认名称
            if (!$('#name').val() && result.subject) {
                $('#name').val(result.subject.substring(0, 50))
            }
            $('#aiGenerateEmailModal').modal('hide')
            successFlash('AI 已生成邮件模板，请检查并修改')
        })
        .error(function(data) {
            modalError(data.responseJSON ? data.responseJSON.message : 'AI 生成失败')
        })
        .always(function() {
            btn.prop('disabled', false).html('<i class="fas fa-magic"></i> 生成')
        })
}

// Preset Template Library functions
var presetTemplates = []

function loadPresetTemplates() {
    api.presetTemplates.get()
        .success(function(data) {
            presetTemplates = data
            renderPresetCards('all')
        })
        .error(function() {
            errorFlash('加载预置模板失败')
        })
}

function renderPresetCards(category) {
    var container = $('#presetCards')
    container.empty()

    var filtered = category === 'all' ? presetTemplates : presetTemplates.filter(function(t) { return t.category === category })

    $.each(filtered, function(i, t) {
        var diffClass = t.difficulty === '初级' ? 'label-success' : t.difficulty === '中级' ? 'label-warning' : 'label-danger'
        var card = '<div class="panel panel-default" style="margin-bottom:10px">' +
            '<div class="panel-body">' +
            '<h5 style="margin-top:0"><b>' + escapeHtml(t.name) + '</b> ' +
            '<span class="label ' + diffClass + '" style="font-size:11px">' + t.difficulty + '</span>' +
            (t.attachment_file ? ' <span class="label label-info" style="font-size:11px" title="导入后自动附带演练附件：' + escapeHtml(t.attachment_file) + '">含附件</span>' : '') +
            '</h5>' +
            '<p style="color:#888;font-size:12.5px;line-height:1.5;margin-bottom:8px">' + escapeHtml(t.description) + '</p>' +
            '<p style="color:#666;font-size:12.5px;line-height:1.5;margin-bottom:8px"><b>主题:</b> ' + escapeHtml(t.subject) + '</p>' +
            '<button class="btn btn-info" onclick="previewPreset(\'' + t.id + '\')"><i class="fas fas fa-eye"></i> 预览</button> ' +
            '<button class="btn btn-primary" onclick="importPreset(\'' + t.id + '\')"><i class="fas fas fa-download"></i> 导入</button>' +
            '</div></div>'
        container.append(card)
    })

    if (filtered.length === 0) {
        container.html('<p style="text-align:center;color:#888;padding:20px">该分类暂无模板</p>')
    }
}

function previewPreset(id) {
    var t = presetTemplates.find(function(x) { return x.id === id })
    if (!t) return

    var html = '<div style="text-align:left">'
    html += '<p><b>发件人:</b> ' + escapeHtml(t.sender_name || '') + '</p>'
    html += '<p><b>主题:</b> ' + escapeHtml(t.subject) + '</p>'
    html += '<hr>'
    html += '<div style="max-height:400px;overflow-y:auto;border:1px solid #ddd;padding:10px;background:#fff">'
    html += t.html || '<p style="color:#888">无HTML内容</p>'
    html += '</div>'
    if (t.text) {
        html += '<hr><p><b>纯文本版本:</b></p>'
        html += '<pre style="max-height:200px;overflow-y:auto;background:#f5f5f5;padding:10px">' + escapeHtml(t.text) + '</pre>'
    }
    html += '</div>'

    Swal.fire({
        title: t.name,
        html: html,
        width: 700,
        confirmButtonText: '关闭'
    })
}

function importPreset(id) {
    Swal.fire({
        title: '确认导入？',
        text: '将此模板导入到您的模板库',
        type: 'question',
        showCancelButton: true,
        confirmButtonText: '导入',
        confirmButtonColor: BrandTheme.primary,
        showLoaderOnConfirm: true,
        preConfirm: function() {
            return new Promise(function(resolve, reject) {
                api.presetImport.post({id: id})
                    .success(function(data) {
                        resolve(data)
                    })
                    .error(function(data) {
                        reject(data.responseJSON ? data.responseJSON.message : '导入失败')
                    })
            })
        }
    }).then(function(result) {
        if (result.value) {
            Swal.fire('导入成功！', '模板已添加到您的模板库', 'success')
            load()
            $('#presetModal').modal('hide')
        }
    })
}
