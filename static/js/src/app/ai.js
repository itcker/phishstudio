// AI Chat Module
var aiChatHistory = []

function toggleAIChat() {
    var drawer = document.getElementById('aiChatDrawer')
    if (drawer.style.display === 'none') {
        drawer.style.display = 'flex'
    } else {
        drawer.style.display = 'none'
    }
}

function quickChat(msg) {
    document.getElementById('aiChatInput').value = msg
    sendAIChat()
}

function sendAIChat() {
    var input = document.getElementById('aiChatInput')
    var msg = input.value.trim()
    if (!msg) return

    input.value = ''
    appendChatMsg('user', msg)
    aiChatHistory.push({role: 'user', content: msg})

    // Show typing indicator
    var typingId = appendChatMsg('bot', '<i class="fas fa-spinner fa-spin"></i> 思考中...')

    api.ai.chat({message: msg, history: aiChatHistory.slice(-10)})
        .success(function(resp) {
            removeChatMsg(typingId)
            var reply = resp.data ? resp.data.reply : (resp.message || '抱歉，我无法回答这个问题。')
            appendChatMsg('bot', reply)
            aiChatHistory.push({role: 'assistant', content: reply})
        })
        .error(function(data) {
            removeChatMsg(typingId)
            var errMsg = data.responseJSON ? data.responseJSON.message : '请求失败'
            appendChatMsg('bot', '抱歉，出错了: ' + errMsg)
        })
}

function appendChatMsg(role, content) {
    var container = document.getElementById('aiChatMessages')
    var id = 'msg_' + (typeof crypto !== 'undefined' && crypto.randomUUID
        ? crypto.randomUUID()
        : Date.now() + '_' + Math.random().toString(36).substr(2, 9))
    var div = document.createElement('div')
    div.id = id
    div.className = role === 'user' ? 'ai-msg-user' : 'ai-msg-bot'
    var bubble = document.createElement('div')
    bubble.className = 'ai-msg-bubble'
    bubble.textContent = content
    div.appendChild(bubble)
    container.appendChild(div)
    container.scrollTop = container.scrollHeight
    return id
}

function removeChatMsg(id) {
    var el = document.getElementById(id)
    if (el) el.remove()
}
