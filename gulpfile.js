/*
 * gulpfile.js
 *
 * Description: The Gophish gulpfile
 */

var gulp = require('gulp'),
    rename = require('gulp-rename'),
    concat = require('gulp-concat'),
    uglify = require('gulp-uglify-es').default,
    cleanCSS = require('gulp-clean-css'),

    js_directory = 'static/js/src/',
    css_directory = 'static/css/',
    vendor_directory = js_directory + 'vendor/',
    app_directory = js_directory + 'app/',
    dest_js_directory = 'static/js/dist/',
    dest_css_directory = 'static/css/dist/';

vendorjs = function () {
    return gulp.src([
            vendor_directory + 'jquery.js',
            vendor_directory + 'bootstrap.min.js',
            vendor_directory + 'moment.min.js',
            vendor_directory + 'papaparse.min.js',
            vendor_directory + 'd3.min.js',
            vendor_directory + 'topojson.min.js',
            vendor_directory + 'datamaps.min.js',
            vendor_directory + 'jquery.dataTables.min.js',
            vendor_directory + 'dataTables.bootstrap.js',
            vendor_directory + 'datetime-moment.js',
            vendor_directory + 'jquery.ui.widget.js',
            vendor_directory + 'jquery.fileupload.js',
            vendor_directory + 'jquery.iframe-transport.js',
            vendor_directory + 'sweetalert2.min.js',
            vendor_directory + 'bootstrap-datetime.js',
            vendor_directory + 'select2.min.js',
            vendor_directory + 'core.min.js',
            vendor_directory + 'highcharts.js',
            vendor_directory + 'ua-parser.min.js'
        ])
        .pipe(concat('vendor.js'))
        .pipe(rename({
            suffix: '.min'
        }))
        .pipe(uglify())
        .pipe(gulp.dest(dest_js_directory));
}

scripts = function () {
    // Gophish app files - non-ES6
    return gulp.src([
            app_directory + 'autocomplete.js',
            app_directory + 'campaign_results.js',
            app_directory + 'campaigns.js',
            app_directory + 'dashboard.js',
            app_directory + 'groups.js',
            app_directory + 'landing_pages.js',
            app_directory + 'sending_profiles.js',
            app_directory + 'settings.js',
            app_directory + 'templates.js',
            app_directory + 'training_pages.js',
            app_directory + 'gophish.js',
            app_directory + 'theme.js',
            app_directory + 'users.js',
            app_directory + 'webhooks.js',
            app_directory + 'passwords.js',
            app_directory + 'ai.js',
            app_directory + 'eml_analysis.js',
            app_directory + 'tour.js'
        ])
        .pipe(rename({
            suffix: '.min'
        }))
        .pipe(uglify().on('error', function (e) {
            console.log(e);
        }))
        .pipe(gulp.dest(dest_js_directory + 'app/'));
}

styles = function () {
    return gulp.src([
            // 1. Framework foundation
            css_directory + 'bootstrap.min.css',
            // 2. Icons (Font Awesome 6)
            css_directory + 'all.min.css',
            // 3. Third-party widget styles
            css_directory + 'jquery.dataTables.min.css',
            css_directory + 'dataTables.bootstrap.css',
            css_directory + 'select2.min.css',
            css_directory + 'select2-bootstrap.min.css',
            css_directory + 'bootstrap-datetime.css',
            css_directory + 'sweetalert2.min.css',
            // 4. Application base styles
            css_directory + 'main.css',
            css_directory + 'dashboard.css',
            // 5. Theme overrides (LAST - highest specificity, minimal !important)
            css_directory + 'theme.css',
        ])
        .pipe(cleanCSS({
            compatibility: 'ie11'
        }))
        .pipe(concat('gophish.css'))
        .pipe(gulp.dest(dest_css_directory));
}

// zxcvbn 密码强度库：单独打成全局脚本（app 代码以经典 <script> 方式使用，不能走 ES import）
zxcvbn = function () {
    return gulp.src('node_modules/zxcvbn/dist/zxcvbn.js')
        .pipe(rename({
            suffix: '.min'
        }))
        .pipe(uglify())
        .pipe(gulp.dest(dest_js_directory));
}

exports.vendorjs = vendorjs
exports.scripts = scripts
exports.styles = styles
exports.zxcvbn = zxcvbn
exports.build = gulp.parallel(vendorjs, scripts, styles, zxcvbn)
exports.default = exports.build
