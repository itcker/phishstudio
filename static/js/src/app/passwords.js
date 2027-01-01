// zxcvbn 由 /js/dist/zxcvbn.min.js 以经典脚本方式全局提供。
// 不能在这里用 ES import：打包管线是 uglify-es 直接压缩、不做 babel 转译，
// import 语句会原样进入产物，导致经典 <script> 加载时直接 SyntaxError。
const StrengthMapping = {
    0: {
        class: 'danger',
        width: '10%',
        status: '非常弱'
    },
    1: {
        class: 'danger',
        width: '25%',
        status: '非常弱'
    },
    2: {
        class: 'warning',
        width: '50%',
        status: '较弱'
    },
    3: {
        class: 'success',
        width: '75%',
        status: '良好'
    },
    4: {
        class: 'success',
        width: '100%',
        status: '非常强'
    }
}

const Progress = document.getElementById("password-strength-container")
const ProgressBar = document.getElementById("password-strength-bar")
const StrengthDescription = document.getElementById("password-strength-description")

// zxcvbn（820KB）按需加载：settings/users 页的密码框只在弹窗里出现，
// 不再在页面首屏同步引入本库——首次输入密码时才注入脚本，加载完成前
// 跳过强度显示（下方 typeof 兜底），之后的输入正常展示。
// reset_password 页仍由模板同步引入（首屏即用，此时 typeof 已是 function，
// 不会重复注入）。src 的 v 参数需与模板版本号同步升级，以命中强缓存。
let zxcvbnRequested = false
const ensureZxcvbn = () => {
    if (zxcvbnRequested || typeof zxcvbn === 'function') return
    zxcvbnRequested = true
    const s = document.createElement('script')
    s.src = '/js/dist/zxcvbn.min.js?v=20261008'
    s.async = true
    document.head.appendChild(s)
}

const updatePasswordStrength = (e) => {
    const candidate = e.target.value
    // If there is no password, clear out the progress bar
    if (!candidate) {
        ProgressBar.style.width = 0
        StrengthDescription.textContent = ""
        Progress.classList.add("hidden")
        return
    }
    // 首次输入触发懒加载；本次未就绪先跳过，下次键入即有强度显示
    ensureZxcvbn()
    if (typeof zxcvbn !== 'function') return
    const score = zxcvbn(candidate).score
    const evaluation = StrengthMapping[score]
    // Update the progress bar
    ProgressBar.classList = `progress-bar progress-bar-${evaluation.class}`
    ProgressBar.style.width = evaluation.width
    StrengthDescription.textContent = evaluation.status
    StrengthDescription.classList = `text-${evaluation.class}`
    Progress.classList.remove("hidden")
}

document.getElementById("password").addEventListener("input", updatePasswordStrength)