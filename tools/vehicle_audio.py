"""Render vehicle loops and gun reports from the takes listed in licenses/audio.md."""

import numpy as np
from scipy import signal
from scipy.io import wavfile

from weapon_audio import AUDIO, MS, RATE, ROOT

TAKES = ROOT / "tools/audio"


def source(name):
    rate, x = wavfile.read((AUDIO if name == "cannon" else TAKES) / (name + ".wav"))
    assert rate == RATE and x.ndim == 1
    return x.astype(float)


def band(x, low, high):
    return signal.sosfilt(signal.butter(2, (low, high), "bandpass", fs=RATE, output="sos"), x)


def rms(x):
    return np.sqrt(np.mean(x ** 2))


def write(name, x):
    wavfile.write(AUDIO / (name + ".wav"), RATE, np.round(31000 * np.tanh(x)).astype(np.int16))


def motors():
    # Keep steady sections. Blend the last half second into the start at equal power.
    takes = {name: source(name)[start * MS:end * MS] for name, start, end in (
        ("aircraft", 0, 6000), ("radial", 1920, 6820), ("diesel", 180, 4080), ("v12", 3060, 6070),
        ("six", 230, 5000), ("tracks", 440, 4010), ("stuart", 200, 6720),
        ("sherman", 280, 7750), ("jeep", 160, 5870),
    )}

    def loop(name, beat, pulse, *layers):
        # For each layer specify take, relative speed, passband and mix weight.
        parts = []
        for take, speed, low, high, weight in layers:
            x = band(signal.resample_poly(takes[take], 100, speed), low, high)
            parts.append(x * weight / rms(x))
        n = min(map(len, parts))
        x = sum(part[:n] for part in parts)
        # Exhaust pulses with bank imbalance and a slow drift in firing cadence.
        if beat:
            t = np.arange(n) / RATE
            phase = 2*np.pi*beat*t + .36*np.sin(8*t) + .58*np.sin(3*t)
            cycle = np.sin(phase) + .38*np.sin(2*phase) + .18*np.sin(3*phase)
            x = x * (1 + pulse * .32 * cycle) + pulse * cycle * (1 + .23*np.sin(phase/2))
        overlap = 500 * MS
        fade = np.linspace(0, np.pi/2, overlap)
        x[-overlap:] = x[-overlap:] * np.cos(fade) + x[:overlap] * np.sin(fade)
        x = x[overlap:]
        write("aircraft" if name == "aircraft" else "engine_" + name, .34 * x / rms(x))

    loop("radial", 42.6, .76, ("radial", 100, 30, 5200, 1), ("sherman", 98, 36, 124, .34))
    loop("diesel", 79, .53, ("diesel", 100, 60, 6600, 1), ("six", 76, 35, 155, .64))
    loop("ford", 44, .45, ("sherman", 104, 30, 2000, 1), ("v12", 103, 140, 3200, .38))
    loop("multibank", 155, .28, ("six", 115, 36, 1700, .72), ("radial", 91, 65, 3100, .6),
         ("stuart", 88, 30, 190, .45))
    loop("cadillac", 54, .31, ("stuart", 102, 40, 2600, 1), ("six", 102, 140, 5300, .53))
    loop("meteor", 93, .57, ("v12", 110, 50, 3500, .9), ("stuart", 117, 55, 1800, .62))
    loop("bedford", 61, .52, ("six", 117, 35, 1150, .74), ("sherman", 83, 32, 180, .7))
    loop("maybach", 68, .52, ("v12", 84, 36, 2300, 1), ("radial", 80, 120, 3300, .5))
    loop("maybach_light", 85, .43, ("v12", 100, 38, 1900, .85), ("six", 106, 85, 3700, .7))
    loop("maybach_six", 41, .47, ("six", 105, 40, 3900, .87), ("v12", 106, 105, 2800, .58))
    loop("praga", 36, .51, ("six", 92, 48, 3200, .8), ("diesel", 85, 180, 2600, .38))
    loop("french", 32, .62, ("jeep", 82, 45, 600, .47), ("six", 122, 42, 3800, .9))
    loop("white", 38, .51, ("six", 100, 44, 3800, 1), ("sherman", 88, 35, 270, .52))
    loop("scout", 46, .42, ("jeep", 121, 76, 3100, .56), ("six", 117, 49, 4300, .9))
    loop("truck", 31, .55, ("six", 82, 35, 3250, 1), ("stuart", 92, 130, 1800, .24))
    loop("willys", 26, .63, ("jeep", 69, 45, 3200, .85), ("six", 97, 90, 4900, .72))
    loop("marine", 48, .54, ("diesel", 62, 33, 1800, .82), ("sherman", 89, 36, 165, .86))
    loop("goliath", 117, .61, ("jeep", 153, 85, 4300, .65), ("six", 136, 310, 5100, .7))
    loop("aircraft", 127, .46, ("aircraft", 100, 40, 2100, 1), ("radial", 149, 64, 2500, .66))
    loop("tracks", 0, 0, ("tracks", 114, 175, 5300, 1))


def guns():
    # Remove dead air before each muzzle flash. Match the energy of the attack,
    # leaving slower howitzer pressure waves and outdoor reflections intact.
    takes = {name: source(name)[start * MS:] for name, start in (
        ("autocannon", 271), ("longgun", 91), ("howitzer", 55), ("cannon", 16),
    )}

    def shot(name, duration, level, *layers):
        mix = np.zeros(duration * MS)
        for take, speed, delay, low, high, weight in layers:
            x = band(signal.resample_poly(takes[take], 100, speed), low, high)
            dest = mix[delay * MS:]
            dest[:len(x)] += x[:len(dest)] * weight / rms(x[:120 * MS])
        mix[:MS] *= np.linspace(0, 1, MS)
        fade = len(mix)//3
        mix[-fade:] *= np.cos(np.linspace(0, np.pi/2, fade)) ** 2
        write(name, level * mix / rms(mix[:120 * MS]))

    shot("gun_20", 650, .37, ("autocannon", 121, 0, 108, 9000, 1),
         ("longgun", 144, 7, 140, 5400, .42))
    shot("gun_37", 1060, .43, ("autocannon", 86, 0, 70, 8000, .84),
         ("longgun", 125, 3, 60, 4200, .66), ("cannon", 149, 23, 80, 1250, .24))
    shot("gun_57", 1420, .46, ("longgun", 112, 0, 76, 8500, 1),
         ("cannon", 126, 16, 50, 3000, .45))
    shot("gun_75", 2030, .49, ("cannon", 110, 0, 36, 4200, 1),
         ("autocannon", 76, 2, 75, 7100, .48), ("howitzer", 136, 62, 65, 1160, .32))
    shot("gun_75_long", 2150, .51, ("longgun", 94, 0, 66, 7400, .85),
         ("cannon", 117, 9, 47, 5100, .68), ("autocannon", 89, 92, 140, 4200, .19))
    shot("gun_75_panther", 2440, .53, ("autocannon", 80, 0, 62, 8400, .58),
         ("longgun", 85, 6, 62, 7500, 1), ("howitzer", 109, 50, 43, 2100, .51))
    shot("gun_76", 2210, .53, ("longgun", 98, 0, 46, 8900, 1),
         ("howitzer", 122, 17, 44, 1780, .54), ("cannon", 116, 87, 100, 3400, .28))
    shot("gun_17pdr", 2510, .55, ("longgun", 84, 0, 55, 8900, .94),
         ("cannon", 99, 14, 33, 5100, .75), ("longgun", 104, 132, 140, 3100, .24))
    shot("gun_88", 2600, .55, ("cannon", 91, 0, 28, 5100, .97),
         ("longgun", 73, 4, 42, 6200, .69), ("howitzer", 103, 74, 35, 880, .45))
    shot("gun_88_long", 2740, .57, ("longgun", 77, 0, 45, 8200, 1),
         ("howitzer", 94, 11, 33, 3300, .59), ("cannon", 97, 52, 48, 4100, .52))
    shot("gun_90", 2700, .56, ("autocannon", 68, 0, 44, 6700, .66),
         ("cannon", 84, 8, 29, 4000, 1), ("longgun", 79, 45, 70, 5200, .52))
    shot("howitzer_75", 1860, .43, ("howitzer", 131, 0, 44, 3400, 1),
         ("autocannon", 83, 4, 88, 5100, .39))
    shot("howitzer_105", 2750, .48, ("howitzer", 94, 0, 29, 3800, 1),
         ("cannon", 89, 32, 28, 870, .42))
    shot("howitzer_150", 3600, .51, ("howitzer", 69, 0, 26, 2700, 1),
         ("cannon", 79, 9, 28, 2050, .53), ("howitzer", 88, 178, 38, 720, .28))


if __name__ == "__main__":
    motors()
    guns()
