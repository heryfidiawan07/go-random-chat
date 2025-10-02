let socket;
let currentUser = null;
let currentSession = null;
let mediaRecorder = null;
let recordingChunks = [];
let recordingTimer = null;

// DOM Elements
const maleBtn = document.getElementById('maleBtn');
const femaleBtn = document.getElementById('femaleBtn');
const loading = document.getElementById('loading');
const chatMessages = document.getElementById('chatMessages');
const waitingScreen = document.getElementById('waitingScreen');
const messageInput = document.getElementById('messageInput');
const textInput = document.getElementById('textInput');
const sendBtn = document.getElementById('sendBtn');
const charCount = document.getElementById('charCount');
const connectionStatus = document.getElementById('connectionStatus');
const imageBtn = document.getElementById('imageBtn');
const voiceBtn = document.getElementById('voiceBtn');
const imageFile = document.getElementById('imageFile');
const voiceFile = document.getElementById('voiceFile');
const recordingModal = document.getElementById('recordingModal');
const stopRecording = document.getElementById('stopRecording');
const cancelRecording = document.getElementById('cancelRecording');
const nextBtn = document.getElementById('nextBtn');
const disconnectBtn = document.getElementById('disconnectBtn');

// Initialize app
document.addEventListener('DOMContentLoaded', function() {
    // Check if we're on chat page and have user data
    if (window.location.pathname === '/chat') {
        initializeChat();
    } else {
        initializeHome();
    }
});

function initializeHome() {
    maleBtn.addEventListener('click', () => selectGender('male'));
    femaleBtn.addEventListener('click', () => selectGender('female'));
}

function initializeChat() {
    const urlParams = new URLSearchParams(window.location.search);
    const userId = urlParams.get('user_id');
    
    if (!userId) {
        window.location.href = '/';
        return;
    }
    
    currentUser = { id: userId };
    initializeWebSocket();
    setupEventListeners();
}

function selectGender(gender) {
    loading.classList.remove('hidden');
    document.querySelectorAll('.gender-btn').forEach(btn => btn.disabled = true);
    
    fetch('/api/join', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify({ gender: gender })
    })
    .then(response => response.json())
    .then(data => {
        if (data.success) {
            window.location.href = `/chat?user_id=${data.user_id}`;
        } else {
            alert('Failed to join: ' + data.message);
            loading.classList.add('hidden');
            document.querySelectorAll('.gender-btn').forEach(btn => btn.disabled = false);
        }
    })
    .catch(error => {
        console.error('Error:', error);
        alert('An error occurred. Please try again.');
        loading.classList.add('hidden');
        document.querySelectorAll('.gender-btn').forEach(btn => btn.disabled = false);
    });
}

function initializeWebSocket() {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const wsUrl = `${protocol}//${window.location.host}/ws?user_id=${currentUser.id}`;
    
    socket = new WebSocket(wsUrl);
    
    socket.onopen = function(event) {
        console.log('WebSocket connected');
        connectionStatus.textContent = 'Connected';
    };
    
    socket.onmessage = function(event) {
        const message = JSON.parse(event.data);
        handleWebSocketMessage(message);
    };
    
    socket.onclose = function(event) {
        console.log('WebSocket disconnected');
        connectionStatus.textContent = 'Disconnected';
        setTimeout(() => {
            if (currentUser) {
                initializeWebSocket();
            }
        }, 3000);
    };
    
    socket.onerror = function(error) {
        console.error('WebSocket error:', error);
        connectionStatus.textContent = 'Connection error';
    };
}

function setupEventListeners() {
    // Text input
    textInput.addEventListener('input', function() {
        charCount.textContent = this.value.length;
    });
    
    textInput.addEventListener('keypress', function(e) {
        if (e.key === 'Enter') {
            sendTextMessage();
        }
    });
    
    sendBtn.addEventListener('click', sendTextMessage);
    
    // Media buttons
    imageBtn.addEventListener('click', () => imageFile.click());
    voiceBtn.addEventListener('click', startVoiceRecording);
    
    // File inputs
    imageFile.addEventListener('change', handleImageUpload);
    voiceFile.addEventListener('change', handleVoiceUpload);
    
    // Recording controls
    stopRecording.addEventListener('click', stopVoiceRecording);
    cancelRecording.addEventListener('click', cancelVoiceRecording);
    
    // Navigation buttons
    nextBtn.addEventListener('click', findNextPartner);
    disconnectBtn.addEventListener('click', disconnect);
}

function handleWebSocketMessage(message) {
    switch (message.type) {
        case 'waiting':
            showWaitingScreen();
            break;
        case 'partner_found':
            hideWaitingScreen();
            currentSession = message.data.session_id;
            connectionStatus.textContent = 'Connected to stranger';
            break;
        case 'partner_disconnected':
            showMessage('System', 'Your chat partner has disconnected.', 'system');
            showWaitingScreen();
            break;
        case 'chat_message':
            displayMessage(message.data);
            break;
        case 'typing':
            showTypingIndicator();
            break;
        case 'stop_typing':
            hideTypingIndicator();
            break;
    }
}

function sendTextMessage() {
    const text = textInput.value.trim();
    if (!text || !currentSession) return;
    
    if (text.length > 255) {
        alert('Message is too long. Maximum 255 characters allowed.');
        return;
    }
    
    const message = {
        type: 'chat_message',
        session_id: currentSession,
        data: {
            type: 'text',
            content: text
        }
    };
    
    socket.send(JSON.stringify(message));
    
    // Display message locally
    displayMessage({
        type: 'text',
        content: text,
        sender_id: currentUser.id,
        created_at: new Date().toISOString()
    });
    
    textInput.value = '';
    charCount.textContent = '0';
}

function handleImageUpload(event) {
    const file = event.target.files[0];
    if (!file) return;
    
    // Validate file size (5MB)
    if (file.size > 5 * 1024 * 1024) {
        alert('Image size must be less than 5MB');
        return;
    }
    
    // Validate file type
    if (!file.type.startsWith('image/')) {
        alert('Please select a valid image file');
        return;
    }
    
    uploadMedia(file, 'image');
}

function handleVoiceUpload(event) {
    const file = event.target.files[0];
    if (!file) return;
    
    // Validate file type
    if (!file.type.startsWith('audio/')) {
        alert('Please select a valid audio file');
        return;
    }
    
    uploadMedia(file, 'voice');
}

function uploadMedia(file, type) {
    const formData = new FormData();
    formData.append(type, file);
    
    const endpoint = type === 'image' ? '/api/upload/image' : '/api/upload/voice';
    
    fetch(endpoint, {
        method: 'POST',
        body: formData
    })
    .then(response => response.json())
    .then(data => {
        if (data.filename) {
            // Send media message via WebSocket
            const message = {
                type: 'chat_message',
                session_id: currentSession,
                data: {
                    type: type,
                    content: '',
                    media_path: data.filename
                }
            };
            
            socket.send(JSON.stringify(message));
            
            // Display message locally
            displayMessage({
                type: type,
                content: '',
                media_path: data.filename,
                sender_id: currentUser.id,
                created_at: new Date().toISOString()
            });
        } else {
            alert('Failed to upload file');
        }
    })
    .catch(error => {
        console.error('Upload error:', error);
        alert('Failed to upload file');
    });
}

function startVoiceRecording() {
    if (!navigator.mediaDevices || !navigator.mediaDevices.getUserMedia) {
        alert('Voice recording is not supported in your browser');
        return;
    }
    
    navigator.mediaDevices.getUserMedia({ audio: true })
        .then(stream => {
            mediaRecorder = new MediaRecorder(stream);
            recordingChunks = [];
            
            mediaRecorder.ondataavailable = event => {
                if (event.data.size > 0) {
                    recordingChunks.push(event.data);
                }
            };
            
            mediaRecorder.onstop = () => {
                stream.getTracks().forEach(track => track.stop());
                const audioBlob = new Blob(recordingChunks, { type: 'audio/wav' });
                const audioFile = new File([audioBlob], 'voice_message.wav', { type: 'audio/wav' });
                uploadMedia(audioFile, 'voice');
                hideRecordingModal();
            };
            
            mediaRecorder.start();
            showRecordingModal();
            
            // Auto-stop after 30 seconds
            recordingTimer = setTimeout(() => {
                if (mediaRecorder && mediaRecorder.state === 'recording') {
                    stopVoiceRecording();
                }
            }, 30000);
        })
        .catch(error => {
            console.error('Error accessing microphone:', error);
            alert('Could not access microphone');
        });
}

function stopVoiceRecording() {
    if (mediaRecorder && mediaRecorder.state === 'recording') {
        mediaRecorder.stop();
    }
    if (recordingTimer) {
        clearTimeout(recordingTimer);
        recordingTimer = null;
    }
}

function cancelVoiceRecording() {
    if (mediaRecorder && mediaRecorder.state === 'recording') {
        mediaRecorder.stop();
    }
    if (recordingTimer) {
        clearTimeout(recordingTimer);
        recordingTimer = null;
    }
    recordingChunks = [];
    hideRecordingModal();
}

function showRecordingModal() {
    recordingModal.classList.remove('hidden');
}

function hideRecordingModal() {
    recordingModal.classList.add('hidden');
}

function displayMessage(messageData) {
    const messageElement = document.createElement('div');
    messageElement.className = 'message flex';
    
    const isOwn = messageData.sender_id === currentUser.id;
    messageElement.classList.add(isOwn ? 'justify-end' : 'justify-start');
    
    const messageContent = document.createElement('div');
    messageContent.className = `max-w-xs lg:max-w-md px-4 py-2 text-white ${isOwn ? 'message-sent' : 'message-received'}`;
    
    switch (messageData.type) {
        case 'text':
            messageContent.textContent = messageData.content;
            break;
        case 'image':
            const img = document.createElement('img');
            img.src = `/api/media?file=${messageData.media_path}&type=image`;
            img.className = 'media-message rounded-lg';
            img.loading = 'lazy';
            messageContent.appendChild(img);
            break;
        case 'voice':
            const voiceContainer = document.createElement('div');
            voiceContainer.className = 'voice-message';
            
            const playBtn = document.createElement('button');
            playBtn.className = 'w-8 h-8 bg-white/20 rounded-full flex items-center justify-center';
            playBtn.innerHTML = `
                <svg class="w-4 h-4" fill="currentColor" viewBox="0 0 24 24">
                    <path d="M8,5.14V19.14L19,12.14L8,5.14Z" />
                </svg>
            `;
            
            const audio = document.createElement('audio');
            audio.src = `/api/media?file=${messageData.media_path}&type=voice`;
            audio.preload = 'metadata';
            
            playBtn.onclick = () => {
                if (audio.paused) {
                    audio.play();
                    playBtn.innerHTML = `
                        <svg class="w-4 h-4" fill="currentColor" viewBox="0 0 24 24">
                            <path d="M14,19H18V5H14M6,19H10V5H6V19Z" />
                        </svg>
                    `;
                } else {
                    audio.pause();
                    playBtn.innerHTML = `
                        <svg class="w-4 h-4" fill="currentColor" viewBox="0 0 24 24">
                            <path d="M8,5.14V19.14L19,12.14L8,5.14Z" />
                        </svg>
                    `;
                }
            };
            
            audio.onended = () => {
                playBtn.innerHTML = `
                    <svg class="w-4 h-4" fill="currentColor" viewBox="0 0 24 24">
                        <path d="M8,5.14V19.14L19,12.14L8,5.14Z" />
                    </svg>
                `;
            };
            
            voiceContainer.appendChild(playBtn);
            voiceContainer.appendChild(document.createTextNode('Voice Message'));
            messageContent.appendChild(voiceContainer);
            break;
    }
    
    messageElement.appendChild(messageContent);
    chatMessages.appendChild(messageElement);
    chatMessages.scrollTop = chatMessages.scrollHeight;
}

function showMessage(sender, text, type = 'system') {
    const messageElement = document.createElement('div');
    messageElement.className = 'message flex justify-center';
    
    const messageContent = document.createElement('div');
    messageContent.className = 'px-4 py-2 bg-gray-600/50 text-gray-300 rounded-full text-sm';
    messageContent.textContent = text;
    
    messageElement.appendChild(messageContent);
    chatMessages.appendChild(messageElement);
    chatMessages.scrollTop = chatMessages.scrollHeight;
}

function showWaitingScreen() {
    waitingScreen.classList.remove('hidden');
    messageInput.classList.add('hidden');
    connectionStatus.textContent = 'Looking for partner...';
}

function hideWaitingScreen() {
    waitingScreen.classList.add('hidden');
    messageInput.classList.remove('hidden');
}

function showTypingIndicator() {
    // Remove existing typing indicator
    const existingIndicator = document.querySelector('.typing-indicator-message');
    if (existingIndicator) {
        existingIndicator.remove();
    }
    
    const messageElement = document.createElement('div');
    messageElement.className = 'message flex justify-start typing-indicator-message';
    
    const messageContent = document.createElement('div');
    messageContent.className = 'message-received px-4 py-2 text-white';
    
    const typingIndicator = document.createElement('div');
    typingIndicator.className = 'typing-indicator flex space-x-1';
    
    for (let i = 0; i < 3; i++) {
        const dot = document.createElement('div');
        dot.className = 'typing-dot';
        typingIndicator.appendChild(dot);
    }
    
    messageContent.appendChild(typingIndicator);
    messageElement.appendChild(messageContent);
    chatMessages.appendChild(messageElement);
    chatMessages.scrollTop = chatMessages.scrollHeight;
}

function hideTypingIndicator() {
    const typingIndicator = document.querySelector('.typing-indicator-message');
    if (typingIndicator) {
        typingIndicator.remove();
    }
}

function findNextPartner() {
    if (currentSession) {
        // End current session
        const message = {
            type: 'end_session',
            session_id: currentSession
        };
        socket.send(JSON.stringify(message));
    }
    
    // Clear chat
    chatMessages.innerHTML = '';
    currentSession = null;
    
    // Start looking for new partner
    showWaitingScreen();
    
    const message = {
        type: 'find_partner',
        user_id: currentUser.id
    };
    socket.send(JSON.stringify(message));
}

function disconnect() {
    if (socket) {
        socket.close();
    }
    window.location.href = '/';
}

// Handle page visibility for cleanup
document.addEventListener('visibilitychange', function() {
    if (document.hidden && socket) {
        // User switched tabs or minimized browser
        const message = {
            type: 'user_away',
            session_id: currentSession
        };
        socket.send(JSON.stringify(message));
    }
});

// Handle page unload
window.addEventListener('beforeunload', function() {
    if (socket) {
        socket.close();
    }
});