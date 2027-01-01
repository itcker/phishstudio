/*
 * 品牌主题色系统：5 套预设，一键切换全站跟随。
 * - CSS 侧：切换 html[data-brand] 属性，由 theme.css 里的预设块覆盖 --brand-primary 一族变量
 * - JS 侧：Swal 确认按钮、Highcharts 图表等运行时取色统一走 BrandTheme.primary / BrandTheme.rgb
 * - 持久化：localStorage（key 见下），页面加载前由 base/login/reset_password 的内联脚本预置属性防闪屏
 * 注意：攻击链状态色（已发送/已点击/已提交等）是统计语义，不随主题变，勿在此取色。
 */
var BrandTheme = {
    // 预设与 theme.css 的 html[data-brand="..."] 块一一对应
    presets: {
        cyan:     { name: '青色',   primary: '#00BCD4', dark: '#0094AB', light: '#40DCEC', rgb: '0,188,212' },
        blue:     { name: '蓝色',   primary: '#1890FF', dark: '#096DD9', light: '#69B4FF', rgb: '24,144,255' },
        green:    { name: '绿色',   primary: '#52C41A', dark: '#389E0D', light: '#95DE64', rgb: '82,196,26' },
        volcano:  { name: '火橙',   primary: '#FA541C', dark: '#D4380D', light: '#FF7A45', rgb: '250,84,28' },
        magenta:  { name: '玫红',   primary: '#EB2F96', dark: '#C41D7F', light: '#FF85C0', rgb: '235,47,150' }
    },
    defaultId: 'cyan',
    storageKey: 'brandTheme',
    current: null,
    // 便捷取色（页面脚本直接读 BrandTheme.primary 等）
    primary: '#00BCD4',
    dark: '#0094AB',
    light: '#40DCEC',
    rgb: '0,188,212',

    apply: function (id, persist) {
        var preset = this.presets[id];
        if (!preset) { id = this.defaultId; preset = this.presets[id]; }
        this.current = id;
        this.primary = preset.primary;
        this.dark = preset.dark;
        this.light = preset.light;
        this.rgb = preset.rgb;
        document.documentElement.setAttribute('data-brand', id);
        if (persist) {
            try { localStorage.setItem(this.storageKey, id); } catch (e) { /* 隐私模式等场景忽略 */ }
        }
        this.refreshMenu();
    },

    // 同步导航栏下拉菜单的选中态
    refreshMenu: function () {
        var menu = document.getElementById('brandThemeMenu');
        if (!menu) return;
        var items = menu.querySelectorAll('li[data-brand]');
        for (var i = 0; i < items.length; i++) {
            items[i].classList[items[i].getAttribute('data-brand') === this.current ? 'add' : 'remove']('active');
        }
    },

    init: function () {
        var saved = null;
        try { saved = localStorage.getItem(this.storageKey); } catch (e) { /* ignore */ }
        // 内联防闪脚本已设置过属性；这里对齐 JS 侧状态并绑定菜单事件
        var attr = document.documentElement.getAttribute('data-brand');
        this.apply(saved || attr || this.defaultId, false);
        var menu = document.getElementById('brandThemeMenu');
        if (menu) {
            menu.addEventListener('click', function (e) {
                var li = e.target.closest ? e.target.closest('li[data-brand]') : null;
                if (!li) return;
                e.preventDefault();
                BrandTheme.apply(li.getAttribute('data-brand'), true);
            });
        }
    }
};

BrandTheme.init();
