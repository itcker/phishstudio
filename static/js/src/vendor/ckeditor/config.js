/**
 * @license Copyright (c) 2003-2018, CKSource - Frederico Knabben. All rights reserved.
 * For licensing, see https://ckeditor.com/legal/ckeditor-oss-license
 */

CKEDITOR.editorConfig = function (config) {
	// Define changes to default configuration here.
	// For complete reference see:
	// http://docs.ckeditor.com/#!/api/CKEDITOR.config

	// The toolbar groups arrangement, optimized for two toolbar rows.
	config.toolbarGroups = [{
			name: 'clipboard',
			groups: ['clipboard', 'undo']
		},
		{
			name: 'editing',
			groups: ['find', 'selection', 'spellchecker']
		},
		{
			name: 'links'
		},
		{
			name: 'insert'
		},
		{
			name: 'forms'
		},
		{
			name: 'tools'
		},
		{
			name: 'document',
			groups: ['mode', 'document', 'doctools']
		},
		{
			name: 'others'
		},
		'/',
		{
			name: 'basicstyles',
			groups: ['basicstyles', 'cleanup']
		},
		{
			name: 'paragraph',
			groups: ['list', 'indent', 'blocks', 'align', 'bidi']
		},
		{
			name: 'styles'
		},
		{
			name: 'colors'
		},
		{
			name: 'about'
		}
	];

	// Remove some buttons provided by the standard plugins, which are
	// not needed in the Standard(s) toolbar.
	config.removeButtons = 'Underline,Subscript,Superscript';

	// Set the most common block elements.
	config.format_tags = 'p;h1;h2;h3;pre';

	// Simplify the dialog windows.
	config.removeDialogTabs = 'image:advanced;link:advanced;link:target';
	config.fullPage = true;
	config.allowedContent = true;
	config.startupMode = "source";
	config.startupShowBorders = false;

	// 关闭内置版本检查：4.22 起编辑器就绪后会联网比对版本并弹
	// 「版本不安全」通知——内网离线环境必然失败，纯属噪音
	config.versionCheck = false;
};