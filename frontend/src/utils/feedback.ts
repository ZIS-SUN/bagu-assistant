import { Howl } from 'howler'

let soundEnabled = true
let vibrationEnabled = true

export function setFeedbackOptions(sound: boolean, vibration: boolean) {
  soundEnabled = sound
  vibrationEnabled = vibration
}

const correctSound = new Howl({
  src: ['/sounds/correct.mp3'],
  volume: 0.6,
  preload: true,
})

const wrongSound = new Howl({
  src: ['/sounds/wrong.mp3'],
  volume: 0.5,
  preload: true,
})

const levelUpSound = new Howl({
  src: ['/sounds/levelup.mp3'],
  volume: 0.7,
  preload: true,
})

export function playCorrect() {
  if (soundEnabled) correctSound.play()
  if (vibrationEnabled) vibrate([50])
}

export function playWrong() {
  if (soundEnabled) wrongSound.play()
  if (vibrationEnabled) vibrate([100, 50, 100])
}

export function playLevelUp() {
  if (soundEnabled) levelUpSound.play()
  if (vibrationEnabled) vibrate([50, 30, 50, 30, 100])
}

function vibrate(pattern: number[]) {
  if ('vibrate' in navigator) {
    navigator.vibrate(pattern)
  }
}
