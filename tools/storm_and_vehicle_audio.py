"""Build thunder, machine gun reloads and hatch movements from the root MP3s."""

import subprocess

import numpy as np
from scipy import signal

from weapon_audio import AUDIO, MS, RATE, ROOT, cut, recording, save


def thunder():
    # Trim the lead-ins: the simulation already delays each report.
    for name, source, start, duration, fade in (
        ("clap", "u_q2hb2391vb-thunder-clap-521194", 570, 6550, 1100),
        ("strike", "universfield-thunder-strike-124463", 245, 9350, 1700),
        ("roll", "freesound_community-big-thunder-clap-99753", 685, 7450, 1350),
        ("peals", "universfield-peals-of-thunder-191992", 685, 8650, 1550),
        ("distant", "capaholiczsfx-distant-thunder-405128", 4960, 6650, 1550),
        ("gentle", "freesound_community-distant-thunder-clap_gentle-72248", 765, 9600, 2200),
    ):
        clip = cut(recording(source, 32, ROOT), start, duration, fade)
        if name in ("distant", "gentle"):
            # Keep the low rolls audible above engine idle on small speakers.
            body = signal.butter(2, (120, 480), "bandpass", fs=RATE, output="sos")
            clip += 1.6 * signal.sosfiltfilt(body, clip)
        # Match the loudest 100 ms of each take before soft limiting.
        power = np.mean(clip.reshape(-1, 50 * MS) ** 2, axis=1)
        level = np.sqrt(np.max((power[:-1] + power[1:]) / 2))
        save(AUDIO / f"thunder_{name}.wav", clip, .46 * np.max(np.abs(clip)) / level)


def reload():
    # Preserve the entire stereo take, including its pauses and final bolt lock.
    # Floating-point PCM keeps decoded peaks above 0 dBFS intact until mixing.
    subprocess.run([
        "ffmpeg", "-v", "error", "-y", "-i", ROOT / "freesound_community-assault-rifle-reload-104296.mp3",
        "-c:a", "pcm_f32le", "-bitexact", AUDIO / "belt.wav",
    ], check=True)


def hatch():
    sheet = recording("freesound_community-metal-sheet-moving-81835", 65, ROOT)
    # The first stop falls just before the 380 ms climb ends.
    opening = cut(sheet, 175, 880, 330)
    save(AUDIO / "hatch_open.wav", opening)

    # Reverse only the sliding metal. Keep the impact and its decay forward,
    # pitching down the body of the slam as heard from behind the armour.
    slide = cut(sheet, 115, 355, 35)[::-1]
    slam = signal.resample_poly(cut(sheet, 493, 365, 245), 3, 2)
    slam *= np.exp(-np.arange(len(slam)) / (155 * MS))
    closing = np.concatenate([slide, slam])
    latch = cut(sheet, 810, 150, 110)
    closing[428 * MS:578 * MS] += .72 * latch
    save(AUDIO / "hatch_close.wav", closing)


if __name__ == "__main__":
    thunder()
    reload()
    hatch()
