let mediaRecorder: MediaRecorder | null = null
let audioChunks: Blob[] = []
const clientApiKey = String(import.meta.env.VITE_API_KEY ?? '').trim()

function pickRecorderMimeType(): string | undefined {
  const candidates = [
    'audio/webm;codecs=opus',
    'audio/webm',
    'audio/mp4',
  ]
  for (const type of candidates) {
    if (typeof MediaRecorder !== 'undefined' && MediaRecorder.isTypeSupported(type)) {
      return type
    }
  }
  return undefined
}

export async function startVoiceRecording(): Promise<void> {
  cancelRecording()
  const stream = await navigator.mediaDevices.getUserMedia({ audio: true })
  const mimeType = pickRecorderMimeType()
  mediaRecorder = mimeType ? new MediaRecorder(stream, { mimeType }) : new MediaRecorder(stream)
  audioChunks = []

  mediaRecorder.ondataavailable = (e) => {
    if (e.data.size > 0) audioChunks.push(e.data)
  }

  mediaRecorder.start()
}

export async function stopAndTranscribe(): Promise<string> {
  return new Promise((resolve, reject) => {
    if (!mediaRecorder) {
      reject(new Error('未开始录音'))
      return
    }
    if (mediaRecorder.state === 'inactive') {
      reject(new Error('录音已停止'))
      return
    }

    mediaRecorder.onstop = async () => {
      const blob = new Blob(audioChunks, { type: audioChunks[0]?.type || 'audio/webm' })
      const stream = mediaRecorder?.stream
      mediaRecorder = null
      stream?.getTracks().forEach(t => t.stop())

      const formData = new FormData()
      const ext = blob.type.includes('mp4') ? 'mp4' : 'webm'
      formData.append('file', blob, `recording.${ext}`)

      try {
        const headers: Record<string, string> = {}
        if (clientApiKey) headers['X-API-Key'] = clientApiKey
        const resp = await fetch('/api/voice/stt', { method: 'POST', headers, body: formData })
        if (!resp.ok) {
          let errMsg = '语音识别失败'
          try {
            const errData = await resp.json()
            errMsg = errData.error || errMsg
          } catch { /* response not JSON */ }
          throw new Error(errMsg)
        }
        const data = await resp.json()
        resolve(data.text || '')
      } catch (e: any) {
        reject(e)
      }
    }

    mediaRecorder.stop()
  })
}

export function cancelRecording() {
  if (mediaRecorder && mediaRecorder.state !== 'inactive') {
    mediaRecorder.stop()
    mediaRecorder.stream.getTracks().forEach(t => t.stop())
  }
  mediaRecorder = null
  audioChunks = []
}

export function isRecordingActive(): boolean {
  return mediaRecorder?.state === 'recording'
}

let currentAudio: HTMLAudioElement | null = null
let currentAudioUrl: string | null = null

export async function speakText(text: string): Promise<void> {
  stopSpeaking()

  try {
    const resp = await fetch('/api/voice/tts', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        ...(clientApiKey ? { 'X-API-Key': clientApiKey } : {}),
      },
      body: JSON.stringify({ text }),
    })

    if (!resp.ok) {
      const err = await resp.json()
      throw new Error(err.error || 'TTS失败')
    }

    const blob = await resp.blob()
    const url = URL.createObjectURL(blob)
    currentAudioUrl = url
    currentAudio = new Audio(url)
    currentAudio.onended = () => {
      if (currentAudioUrl) {
        URL.revokeObjectURL(currentAudioUrl)
        currentAudioUrl = null
      }
    }
    await currentAudio.play()
  } catch (e) {
    console.error('TTS error:', e)
    throw e
  }
}

export function stopSpeaking() {
  if (currentAudio) {
    currentAudio.pause()
    currentAudio = null
  }
  if (currentAudioUrl) {
    URL.revokeObjectURL(currentAudioUrl)
    currentAudioUrl = null
  }
}

export function isSpeaking(): boolean {
  return currentAudio !== null && !currentAudio.paused
}
