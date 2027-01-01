var trainingPages = []

// Save attempts to POST or PUT a training page
function save(idx) {
    var tp = {
        name: $("#name").val(),
        html: CKEDITOR.instances["html_editor"].getData(),
        quiz_json: $("#quiz_json").val()
    }
    if (idx != -1) {
        tp.id = trainingPages[idx].id
        api.trainingPageId.put(tp)
            .success(function (data) {
                successFlash("培训页面编辑成功！")
                load()
                dismiss()
            })
            .error(function (data) {
                modalError(data.responseJSON.message)
            })
    } else {
        api.trainingPages.post(tp)
            .success(function (data) {
                successFlash("培训页面添加成功！")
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
    $("#html_editor").val("")
    $("#quiz_json").val("")
    $("#modal").modal('hide')
}

var deleteTrainingPage = function (idx) {
    Swal.fire({
        title: "确认删除？",
        text: "此操作将删除该培训页面，且无法撤销！",
        type: "warning",
        animation: false,
        showCancelButton: true,
        confirmButtonText: "删除 " + escapeHtml(trainingPages[idx].name),
        confirmButtonColor: BrandTheme.primary,
        reverseButtons: true,
        allowOutsideClick: false,
        preConfirm: function () {
            return new Promise(function (resolve, reject) {
                api.trainingPageId.delete(trainingPages[idx].id)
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
                '该培训页面已被删除！',
                'success'
            ).then(function () {
                location.reload()
            });
        }
    })
}

// CKEditor 按需加载后注册对话框定制钩子（原为页面加载时同步注册，
// 库懒加载后挪到首次实例化前，标志位防重复绑定）
var ckeditorDialogHookRegistered = false
function registerCKEditorDialogHook() {
    if (ckeditorDialogHookRegistered) return
    ckeditorDialogHookRegistered = true
    CKEDITOR.on('dialogDefinition', function (ev) {
        var dialogName = ev.data.name;
        var dialogDefinition = ev.data.definition;
        if (dialogName == 'link') {
            dialogDefinition.minWidth = 500
            dialogDefinition.minHeight = 100
            var infoTab = dialogDefinition.getContents('info');
            infoTab.get('linkType').hidden = true;
        }
    });
}

function edit(idx) {
    $("#modalSubmit").unbind('click').click(function () {
        save(idx)
    })
    ensureCKEditor(function () {
        registerCKEditorDialogHook()
        $("#html_editor").ckeditor()
    })
    if (idx != -1) {
        $("#modalLabel").text("编辑培训页面")
        var tp = trainingPages[idx]
        $("#name").val(tp.name)
        $("#html_editor").val(tp.html)
        $("#quiz_json").val(tp.quiz_json || "")
    } else {
        $("#modalLabel").text("新建培训页面")
    }
}

function load() {
    $("#trainingPagesTable").hide()
    $("#emptyMessage").hide()
    $("#loading").show()
    api.trainingPages.get()
        .success(function (tps) {
            trainingPages = tps
            $("#loading").hide()
            if (trainingPages.length > 0) {
                $("#trainingPagesTable").show()
                trainingPagesTable = $("#trainingPagesTable").DataTable({
                    destroy: true,

                    columnDefs: [{
                        orderable: false,
                        targets: "no-sort"
                    }, {
                        width: "40%",
                        targets: 0
                    }, {
                        width: "40%",
                        targets: 1
                    }, {
                        width: "20%",
                        targets: 2
                    }]
                });
                trainingPagesTable.clear()
                trainingPageRows = []
                $.each(trainingPages, function (i, tp) {
                    trainingPageRows.push([
                        escapeHtml(tp.name),
                        moment(tp.modified_date).format('YYYY-MM-DD HH:mm:ss'),
                        "<div class='pull-right'><span data-toggle='modal' data-backdrop='static' data-target='#modal'><button class='btn btn-primary' data-toggle='tooltip' data-placement='left' title='编辑页面' onclick='edit(" + i + ")'>\
                    <i class='fas fa-pencil'></i>\
                    </button></span>\
                    <button class='btn btn-danger' data-toggle='tooltip' data-placement='left' title='删除页面' onclick='deleteTrainingPage(" + i + ")'>\
                    <i class='fas fa-trash-can'></i>\
                    </button></div>"
                    ])
                })
                trainingPagesTable.rows.add(trainingPageRows).draw()
                $('[data-toggle="tooltip"]').tooltip()
            } else {
                $("#emptyMessage").show()
            }
        })
        .error(function () {
            $("#loading").hide()
            errorFlash("获取培训页面列表失败")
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
    $.fn.modal.Constructor.prototype.enforceFocus = function () {
        $(document)
            .off('focusin.bs.modal')
            .on('focusin.bs.modal', $.proxy(function (e) {
                if (
                    this.$element[0] !== e.target && !this.$element.has(e.target).length
                    &&
                    !$(e.target).closest('.cke_dialog, .cke').length
                ) {
                    this.$element.trigger('focus');
                }
            }, this));
    };
    // Scrollbar fix
    $(document).on('hidden.bs.modal', '.modal', function () {
        $('.modal:visible').length && $(document.body).addClass('modal-open');
    });
    $('#modal').on('hidden.bs.modal', function (event) {
        dismiss()
    });

    // Preset training page library events
    $('#presetTrainingModal').on('shown.bs.modal', function() {
        if (presetTrainingPages.length === 0) {
            loadPresetTrainingPages()
        }
    })
    $('#presetTrainingCategories').on('click', 'a', function(e) {
        e.preventDefault()
        $('#presetTrainingCategories li').removeClass('active')
        $(this).parent().addClass('active')
        renderPresetTrainingCards($(this).data('category'))
    })

    load()
})

// Preset Training Page Library functions
var presetTrainingPages = []

function loadPresetTrainingPages() {
    api.presetTrainingPages.get()
        .success(function(data) {
            presetTrainingPages = data
            renderPresetTrainingCards('all')
        })
        .error(function() {
            errorFlash('加载预置培训页面失败')
        })
}

function renderPresetTrainingCards(category) {
    var container = $('#presetTrainingCards')
    container.empty()

    var filtered = category === 'all' ? presetTrainingPages : presetTrainingPages.filter(function(t) { return t.category === category })

    $.each(filtered, function(i, t) {
        var diffClass = t.difficulty === '初级' ? 'label-success' : t.difficulty === '中级' ? 'label-warning' : 'label-danger'
        // 统计测验题数
        var quizCount = 0
        try { quizCount = (JSON.parse(t.quiz_json) || []).length } catch (e) { quizCount = 0 }
        var quizBadge = quizCount > 0
            ? ' <span class="label label-info" style="font-size:11px" title="配套测验题数"><i class="fas fa-question-circle"></i> ' + quizCount + ' 题</span>'
            : ''
        var card = '<div class="panel panel-default" style="margin-bottom:10px">' +
            '<div class="panel-body">' +
            '<h5 style="margin-top:0"><b>' + escapeHtml(t.name) + '</b> ' +
            '<span class="label ' + diffClass + '" style="font-size:11px">' + t.difficulty + '</span>' + quizBadge + '</h5>' +
            '<p style="color:#888;font-size:12.5px;line-height:1.5;margin-bottom:8px">' + escapeHtml(t.description) + '</p>' +
            '<button class="btn btn-info" onclick="previewPresetTraining(\'' + t.id + '\')"><i class="fas fa-eye"></i> 预览</button> ' +
            '<button class="btn btn-primary" onclick="importPresetTraining(\'' + t.id + '\')"><i class="fas fa-download"></i> 导入</button>' +
            '</div></div>'
        container.append(card)
    })

    if (filtered.length === 0) {
        container.html('<p style="text-align:center;color:#888;padding:20px">该分类暂无培训页面</p>')
    }
}

function previewPresetTraining(id) {
    var t = presetTrainingPages.find(function(x) { return x.id === id })
    if (!t) return

    var quizCount = 0
    try { quizCount = (JSON.parse(t.quiz_json) || []).length } catch (e) { quizCount = 0 }

    Swal.fire({
        title: escapeHtml(t.name),
        html: '<p style="text-align:left;color:#888;margin:0 0 10px">配套测验：' + (quizCount > 0 ? quizCount + ' 题（导入后自动附带）' : '无') + '</p>' +
              '<iframe id="presetTrainingPreviewFrame" style="width:100%;height:400px;border:1px solid #ddd;border-radius:6px;background:#fff"></iframe>',
        width: 760,
        confirmButtonText: '关闭',
        onOpen: function() {
            $('#presetTrainingPreviewFrame').attr('srcdoc', t.html)
        }
    })
}

function importPresetTraining(id) {
    Swal.fire({
        title: '确认导入？',
        text: '将此培训页面（含测验题）导入到您的培训页面库',
        type: 'question',
        showCancelButton: true,
        confirmButtonText: '导入',
        confirmButtonColor: BrandTheme.primary,
        showLoaderOnConfirm: true,
        preConfirm: function() {
            return new Promise(function(resolve, reject) {
                api.presetTrainingImport.post({id: id})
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
            Swal.fire('导入成功！', '培训页面已添加到您的培训页面库', 'success')
            load()
            $('#presetTrainingModal').modal('hide')
        }
    })
}

function aiGenerateTraining() {
    $('#aiGenerateTrainingModal').modal('show')
}

function submitAIGenerateTraining() {
    var btn = $('#aiTrainingSubmit')
    btn.prop('disabled', true).html('<i class="fas fa-spinner fa-spin"></i> 生成中...')
    var data = {
        topic: $('#ai_training_topic').val(),
        difficulty: $('#ai_training_difficulty').val()
    }
    api.ai.generate_training_page(data)
        .success(function (resp) {
            var result = resp.data
            if (result.html) {
                CKEDITOR.instances["html_editor"].setData(result.html)
            }
            if (result.quiz_json) {
                // quiz_json may be a string or an array from AI
                var quizStr = typeof result.quiz_json === 'string'
                    ? result.quiz_json
                    : JSON.stringify(result.quiz_json, null, 2)
                $('#quiz_json').val(quizStr)
            }
            $('#aiGenerateTrainingModal').modal('hide')
            successFlash('培训页面已生成！')
        })
        .error(function (data) {
            $('#aiTrainingModal\\.flashes').empty().append(
                '<div style="text-align:center" class="alert alert-danger">' +
                '<i class="fas fa-exclamation-circle"></i> ' + escapeHtml(data.responseJSON.message) + '</div>'
            )
        })
        .always(function () {
            btn.prop('disabled', false).html('<i class="fas fa-magic"></i> 生成')
        })
}