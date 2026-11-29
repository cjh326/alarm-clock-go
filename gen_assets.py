# -*- coding: utf-8 -*-
"""生成定时闹钟GO的资源文件：默认提示音 WAV、应用图标 PNG、托盘 PNG、ICO"""
import math
import struct
import wave
import zlib
import os

ROOT = os.path.dirname(os.path.abspath(__file__))
os.makedirs(os.path.join(ROOT, 'build', 'windows'), exist_ok=True)
os.makedirs(os.path.join(ROOT, 'assets'), exist_ok=True)

# ---------------- 1. 默认提示音：柔和的三音上行钟声 ----------------
SR = 44100
notes = [783.99, 987.77, 1318.51]  # G5 B5 E6，柔和上行
seg_len = 0.9
total = int(SR * seg_len * len(notes)) + int(SR * 0.5)
samples = []
for i, freq in enumerate(notes):
    start = int(SR * seg_len * i)
    dur = int(SR * seg_len)
    for t in range(dur):
        tt = t / SR
        # 指数衰减包络 + 基音与两个泛音，模拟钟声
        env = math.exp(-3.5 * tt)
        v = (math.sin(2*math.pi*freq*tt) * 0.6
             + math.sin(2*math.pi*freq*2*tt) * 0.22
             + math.sin(2*math.pi*freq*3.01*tt) * 0.10)
        idx = start + t
        while idx >= len(samples):
            samples.append(0.0)
        samples[idx] += v * env * 0.32
# 尾部补零 + 轻微整体淡入避免爆音
tail = int(SR * 0.5)
while len(samples) < int(SR*seg_len*len(notes)) + tail:
    samples.append(0.0)
peak = max(abs(s) for s in samples) or 1.0
frames = b''.join(struct.pack('<h', int(max(-1, min(1, s/peak*0.85)) * 32767)) for s in samples)
with wave.open(os.path.join(ROOT, 'assets', 'default_alarm.wav'), 'wb') as w:
    w.setnchannels(1)
    w.setsampwidth(2)
    w.setframerate(SR)
    w.writeframes(frames)
print('default_alarm.wav OK, %d frames, %.1fs' % (len(samples), len(samples)/SR))

# ---------------- 2. 图标 PNG（纯 Python PNG writer） ----------------
def write_png(path, w, h, get_rgba):
    def chunk(tag, data):
        c = struct.pack('>I', len(data)) + tag + data
        return c + struct.pack('>I', zlib.crc32(tag + data) & 0xffffffff)
    raw = b''
    for y in range(h):
        row = b'\x00'
        for x in range(w):
            row += bytes(get_rgba(x, y))
        raw += row
    png = (b'\x89PNG\r\n\x1a\n'
           + chunk(b'IHDR', struct.pack('>IIBBBBB', w, h, 8, 6, 0, 0, 0))
           + chunk(b'IDAT', zlib.compress(raw, 9))
           + chunk(b'IEND', b''))
    with open(path, 'wb') as f:
        f.write(png)
    print(os.path.basename(path), 'OK', len(png), 'bytes')

def seg_dist(px, py, x1, y1, x2, y2):
    """点到线段距离"""
    dx, dy = x2-x1, y2-y1
    L2 = dx*dx + dy*dy
    if L2 == 0:
        return math.hypot(px-x1, py-y1)
    t = max(0, min(1, ((px-x1)*dx + (py-y1)*dy) / L2))
    return math.hypot(px - (x1+t*dx), py - (y1+t*dy))

def rounded_alpha(x, y, size, r):
    """圆角矩形内部判断，带 1px 抗锯齿"""
    if x < 0 or y < 0 or x >= size or y >= size:
        return 0.0
    cx = min(max(x, r), size-1-r)
    cy = min(max(y, r), size-1-r)
    d = math.hypot(x-cx, y-cy)
    if d <= r - 1: return 1.0
    if d >= r + 1: return 0.0
    return (r + 1 - d) / 2

def icon_pixel(x, y, S):
    """S=画布边长；朱砂红圆角方块 + 白色时钟"""
    r = int(S * 0.22)
    base = rounded_alpha(x, y, S, r)
    if base <= 0:
        return (0, 0, 0, 0)
    # 背景微渐变（左上亮）
    g = 1 - 0.12 * ((x + y) / (2*S))
    bg = (int(166*g), int(63*g), int(54*g), int(255*base))
    cx = cy = S/2
    R = S * 0.30          # 表盘外半径
    ring_w = S * 0.045
    d = math.hypot(x-cx, y-cy)
    # 表盘白环
    if abs(d - R) <= ring_w/2 + 0.5:
        a = min(1.0, (ring_w/2 + 0.5 - abs(d - R)))
        return blend(bg, (255, 248, 239), a*base)
    # 刻度：12/3/6/9 四个点
    for ang in (90, 180, 270, 0):
        ax = cx + (R - ring_w*2.2) * math.cos(math.radians(ang))
        ay = cy - (R - ring_w*2.2) * math.sin(math.radians(ang))
        if math.hypot(x-ax, y-ay) <= S*0.018:
            return blend(bg, (255, 248, 239), base)
    # 指针：时针向上（10:08 风格偏左），分针指向右上
    hour = seg_dist(x, y, cx, cy, cx - S*0.02, cy - S*0.13) <= S*0.035
    minute = seg_dist(x, y, cx, cy, cx + S*0.155, cy - S*0.155) <= S*0.028
    # 中心圆点
    center = d <= S*0.045
    if hour or minute or center:
        return blend(bg, (255, 248, 239), base)
    return bg

def blend(bg, fg, a):
    if a <= 0: return bg
    a = min(1.0, a)
    return (int(bg[0]*(1-a)+fg[0]*a), int(bg[1]*(1-a)+fg[1]*a),
            int(bg[2]*(1-a)+fg[2]*a), bg[3])

def make_icon(size):
    return lambda x, y: icon_pixel(x, y, size)

icon512 = os.path.join(ROOT, 'build', 'appicon.png')
write_png(icon512, 512, 512, make_icon(512))
write_png(os.path.join(ROOT, 'assets', 'tray.png'), 64, 64, make_icon(64))

# ---------------- 3. ICO：把 512 的 PNG 包成多尺寸 ICO ----------------
with open(icon512, 'rb') as f:
    png_bytes = f.read()
ico = struct.pack('<HHH', 0, 1, 1)  # ICONDIR, 1 张图
ico += struct.pack('<BBBBHHII', 0, 0, 0, 0, 1, 32, len(png_bytes), 22)  # 256 用 0 表示
ico += png_bytes
with open(os.path.join(ROOT, 'build', 'windows', 'icon.ico'), 'wb') as f:
    f.write(ico)
print('icon.ico OK')
