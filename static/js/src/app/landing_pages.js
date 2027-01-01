/*
	landing_pages.js
	Handles the creation, editing, and deletion of landing pages
	Author: Jordan Wright <github.com/jordan-wright>
*/
var pages = []


// Save attempts to POST to /templates/
function save(idx) {
    var page = {}
    page.name = $("#name").val()
    editor = CKEDITOR.instances["html_editor"]
    page.html = editor.getData()
    page.capture_credentials = $("#capture_credentials_checkbox").prop("checked")
    page.capture_passwords = $("#capture_passwords_checkbox").prop("checked")
    page.redirect_url = $("#redirect_url_input").val()
    page.training_page_id = parseInt($("#training_page_id").val()) || 0
    if (idx != -1) {
        page.id = pages[idx].id
        api.pageId.put(page)
            .success(function (data) {
                successFlash("钓鱼页面编辑成功！")
                load()
                dismiss()
            })
    } else {
        // Submit the page
        api.pages.post(page)
            .success(function (data) {
                successFlash("钓鱼页面添加成功！")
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
    $("#url").val("")
    $("#redirect_url_input").val("")
    $("#training_page_id").val("0")
    $("#modal").find("input[type='checkbox']").prop("checked", false)
    $("#capture_passwords").hide()
    $("#redirect_url").hide()
    $("#modal").modal('hide')
}

var deletePage = function (idx) {
    Swal.fire({
        title: "确认删除？",
        text: "此操作将删除该钓鱼页面，且无法撤销！",
        type: "warning",
        animation: false,
        showCancelButton: true,
        confirmButtonText: "删除 " + escapeHtml(pages[idx].name),
        confirmButtonColor: BrandTheme.primary,
        reverseButtons: true,
        allowOutsideClick: false,
        preConfirm: function () {
            return new Promise(function (resolve, reject) {
                api.pageId.delete(pages[idx].id)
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
                '该钓鱼页面已被删除！',
                'success'
            ).then(function () {
                location.reload()
            });
        }
    })
}

function importSite() {
    url = $("#url").val()
    if (!url) {
        modalError("未指定URL地址！")
    } else {
        api.clone_site({
                url: url,
                include_resources: false
            })
            .success(function (data) {
                $("#html_editor").val(data.html)
                CKEDITOR.instances["html_editor"].setMode('wysiwyg')
                $("#importSiteModal").modal("hide")
            })
            .error(function (data) {
                modalError(data.responseJSON.message)
            })
    }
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
    ensureCKEditor(function () {
        registerCKEditorDialogHook()
        $("#html_editor").ckeditor()
        setupAutocomplete(CKEDITOR.instances["html_editor"])
    })
    var page = {}
    var currentTrainingPageId = 0
    if (idx != -1) {
        $("#modalLabel").text("编辑钓鱼页面")
        page = pages[idx]
        $("#name").val(page.name)
        $("#html_editor").val(page.html)
        $("#capture_credentials_checkbox").prop("checked", page.capture_credentials)
        $("#capture_passwords_checkbox").prop("checked", page.capture_passwords)
        $("#redirect_url_input").val(page.redirect_url)
        currentTrainingPageId = page.training_page_id || 0
        if (page.capture_credentials) {
            $("#capture_passwords").show()
            $("#redirect_url").show()
        }
    } else {
        $("#modalLabel").text("新建钓鱼页面")
    }
    // Load training pages into dropdown
    api.trainingPages.get().success(function(tps) {
        var sel = $("#training_page_id");
        sel.find("option:not(:first)").remove();
        $.each(tps, function(i, tp) {
            sel.append('<option value="'+tp.id+'">' + escapeHtml(tp.name) + '</option>');
        });
        if (currentTrainingPageId) {
            sel.val(currentTrainingPageId);
        }
    })
}

function copy(idx) {
    $("#modalSubmit").unbind('click').click(function () {
        save(-1)
    })
    ensureCKEditor(function () {
        registerCKEditorDialogHook()
        $("#html_editor").ckeditor()
    })
    var page = pages[idx]
    $("#name").val("副本 - " + page.name)
    $("#html_editor").val(page.html)
}

function load() {
    /*
        load() - Loads the current pages using the API
    */
    $("#pagesTable").hide()
    $("#emptyMessage").hide()
    $("#loading").show()
    api.pages.get()
        .success(function (ps) {
            pages = ps
            $("#loading").hide()
            if (pages.length > 0) {
                $("#pagesTable").show()
                pagesTable = $("#pagesTable").DataTable({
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
                pagesTable.clear()
                pageRows = []
                $.each(pages, function (i, page) {
                    pageRows.push([
                        escapeHtml(page.name),
                        moment(page.modified_date).format('YYYY-MM-DD HH:mm:ss'),
                        "<div class='pull-right'><span data-toggle='modal' data-backdrop='static' data-target='#modal'><button class='btn btn-primary' data-toggle='tooltip' data-placement='left' title='编辑页面' onclick='edit(" + i + ")'>\
                    <i class='fas fa-pencil'></i>\
                    </button></span>\
            <span data-toggle='modal' data-target='#modal'><button class='btn btn-primary' data-toggle='tooltip' data-placement='left' title='复制页面' onclick='copy(" + i + ")'>\
                    <i class='fas fa-copy'></i>\
                    </button></span>\
                    <button class='btn btn-danger' data-toggle='tooltip' data-placement='left' title='删除页面' onclick='deletePage(" + i + ")'>\
                    <i class='fas fa-trash-can'></i>\
                    </button></div>"
                    ])
                })
                pagesTable.rows.add(pageRows).draw()
                $('[data-toggle="tooltip"]').tooltip()
            } else {
                $("#emptyMessage").show()
            }
        })
        .error(function () {
            $("#loading").hide()
            errorFlash("获取钓鱼页面列表失败")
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
    $("#capture_credentials_checkbox").change(function () {
        $("#capture_passwords").toggle()
        $("#redirect_url").toggle()
    })

    // Preset landing page library events
    $('#presetPageModal').on('shown.bs.modal', function() {
        if (presetPages.length === 0) {
            loadPresetPages()
        }
    })
    $('#presetPageCategories').on('click', 'a', function(e) {
        e.preventDefault()
        $('#presetPageCategories li').removeClass('active')
        $(this).parent().addClass('active')
        renderPresetPageCards($(this).data('category'))
    })

    load()
})

// Preset Landing Page Library functions
var presetPages = []

function loadPresetPages() {
    api.presetPages.get()
        .success(function(data) {
            presetPages = data
            renderPresetPageCards('all')
        })
        .error(function() {
            errorFlash('加载预置页面失败')
        })
}

function renderPresetPageCards(category) {
    var container = $('#presetPageCards')
    container.empty()

    var filtered = category === 'all' ? presetPages : presetPages.filter(function(p) { return p.category === category })

    $.each(filtered, function(i, p) {
        var diffClass = p.difficulty === '初级' ? 'label-success' : p.difficulty === '中级' ? 'label-warning' : 'label-danger'
        var card = '<div class="panel panel-default" style="margin-bottom:10px">' +
            '<div class="panel-body">' +
            '<h5 style="margin-top:0"><b>' + escapeHtml(p.name) + '</b> ' +
            '<span class="label ' + diffClass + '" style="font-size:11px">' + p.difficulty + '</span></h5>' +
            '<p style="color:#888;font-size:12.5px;line-height:1.5;margin-bottom:8px">' + escapeHtml(p.description) + '</p>' +
            '<button class="btn btn-info" onclick="previewPresetPage(\'' + p.id + '\')"><i class="fas fa-eye"></i> 预览</button> ' +
            '<button class="btn btn-primary" onclick="importPresetPage(\'' + p.id + '\')"><i class="fas fa-download"></i> 导入</button>' +
            '</div></div>'
        container.append(card)
    })

    if (filtered.length === 0) {
        container.html('<p style="text-align:center;color:#888;padding:20px">该分类暂无页面</p>')
    }
}

function previewPresetPage(id) {
    var p = presetPages.find(function(x) { return x.id === id })
    if (!p) return

    Swal.fire({
        title: escapeHtml(p.name),
        html: '<iframe id="presetPagePreviewFrame" style="width:100%;height:420px;border:1px solid #ddd;border-radius:6px;background:#fff"></iframe>',
        width: 760,
        confirmButtonText: '关闭',
        onOpen: function() {
            $('#presetPagePreviewFrame').attr('srcdoc', p.html)
        }
    })
}

function importPresetPage(id) {
    Swal.fire({
        title: '确认导入？',
        text: '将此钓鱼页面导入到您的页面库（默认开启凭据捕获，不捕获密码明文）',
        type: 'question',
        showCancelButton: true,
        confirmButtonText: '导入',
        confirmButtonColor: BrandTheme.primary,
        showLoaderOnConfirm: true,
        preConfirm: function() {
            return new Promise(function(resolve, reject) {
                api.presetPageImport.post({id: id})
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
            Swal.fire('导入成功！', '页面已添加到您的钓鱼页面库', 'success')
            load()
            $('#presetPageModal').modal('hide')
        }
    })
}
