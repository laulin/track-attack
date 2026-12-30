"""Rebuild weapon WAVs from the four supplied MP3s with FFmpeg, NumPy and SciPy."""

from pathlib import Path
import subprocess

import numpy as np
from scipy import signal
from scipy.io import wavfile

ROOT = Path(__file__).resolve().parents[1]
AUDIO = ROOT / "src/assets/audio"
PREVIEWS = ROOT / ".local/audio"
RATE = 24000
MS = RATE // 1000


def recording(name, low_cut, directory=AUDIO):
    raw = subprocess.check_output([
        "ffmpeg", "-v", "error", "-i", directory / (name + ".mp3"),
        "-ac", "1", "-ar", str(RATE), "-f", "f32le", "-",
    ])
    highpass = signal.butter(2, low_cut, "highpass", fs=RATE, output="sos")
    return signal.sosfilt(highpass, np.frombuffer(raw, dtype="<f4"))


def cut(source, start, duration, fade):
    clip = source[start * MS:(start + duration) * MS].copy()
    clip[:MS] *= np.linspace(0, 1, MS)
    clip[-fade * MS:] *= np.cos(np.linspace(0, np.pi / 2, fade * MS)) ** 2
    return clip


def save(path, clip, drive=1.3):
    # Round off brief peaks and leave headroom for overlapping voices.
    clip = np.tanh(clip * (drive / np.max(np.abs(clip))))
    wavfile.write(path, RATE, np.round(clip * 32000).astype(np.int16))


def mg42():
    source = recording("sovetsky_rastov72-mg42-sound-effect-287471", 58)
    # Bring the crack forward over the low rumble of vehicle engines.
    presence = signal.butter(2, (1700, 5500), "bandpass", fs=RATE, output="sos")
    source += .55 * signal.sosfiltfilt(presence, source)
    # Three clean singles precede sustained fire. Keep their open-air decay.
    shots = [cut(source, t, 690, 480) for t in (181, 1104, 2080)]
    save(PREVIEWS / "mg42.wav", shots[0])

    # Mix at sample resolution so the cyclic rate is independent of frame time.
    spacing = RATE * 60 // 1200
    rng = np.random.default_rng(42)
    for variant, count in enumerate((7, 10, 13)):
        burst = np.zeros((count - 1) * spacing + len(shots[0]))
        for i in range(count):
            shot = shots[(i + variant) % len(shots)]
            if 0 < i < count - 1:
                # Vary individual strikes without moving the next onset.
                shot = signal.resample(shot, round(len(shot) * rng.uniform(.96, 1.04)))
                shot = cut(shot, 0, 155, 102) * rng.uniform(.69, .88)
            offset = i * spacing
            burst[offset:offset + len(shot)] += shot
        save(AUDIO / f"mg42_{count}.wav", burst)


if __name__ == "__main__":
    heavy = recording("freesound_community-072807_heavy-machine-gun-50-caliber-39765", 45)
    light = recording("freesound_community-076415_light-machine-gun-m249-39827", 98)
    light = signal.sosfilt(signal.butter(2, 6800, fs=RATE, output="sos"), light)
    mortar = recording("freesound_community-mortar-96223", 44)
    PREVIEWS.mkdir(parents=True, exist_ok=True)
    save(PREVIEWS / "heavy-preview.wav", cut(heavy, 55, 820, 390))
    save(AUDIO / "m1919.wav", cut(light, 125, 445, 330))
    save(AUDIO / "mortar.wav", cut(mortar, 43, 1150, 1020))
    mg42()
