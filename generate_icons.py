import struct
import zlib
import os
import math

def create_png(width, height, get_pixel_fn):
    raw_data = bytearray()
    for y in range(height):
        raw_data.append(0) # Filter type 0 (None)
        for x in range(width):
            r, g, b, a = get_pixel_fn(x, y, width, height)
            raw_data.extend([int(r), int(g), int(b), int(a)])
    
    compressed = zlib.compress(bytes(raw_data), 9)
    
    png = bytearray(b'\x89PNG\r\n\x1a\n')
    
    # IHDR Chunk
    ihdr_data = struct.pack('>IIBBBBB', width, height, 8, 6, 0, 0, 0)
    ihdr_crc = zlib.crc32(b'IHDR' + ihdr_data) & 0xffffffff
    png.extend(struct.pack('>I', len(ihdr_data)))
    png.extend(b'IHDR')
    png.extend(ihdr_data)
    png.extend(struct.pack('>I', ihdr_crc))
    
    # IDAT Chunk
    idat_crc = zlib.crc32(b'IDAT' + compressed) & 0xffffffff
    png.extend(struct.pack('>I', len(compressed)))
    png.extend(b'IDAT')
    png.extend(compressed)
    png.extend(struct.pack('>I', idat_crc))
    
    # IEND Chunk
    iend_crc = zlib.crc32(b'IEND') & 0xffffffff
    png.extend(struct.pack('>I', 0))
    png.extend(b'IEND')
    png.extend(struct.pack('>I', iend_crc))
    
    return bytes(png)

def get_cinelog_pixel(x, y, width, height):
    # Normalized coords from 0 to 32
    nx = (x + 0.5) / width * 32.0
    ny = (y + 0.5) / height * 32.0
    
    # Colors
    bg_r, bg_g, bg_b = 10, 10, 12
    crimson_r, crimson_g, crimson_b = 229, 9, 20
    tint_r, tint_g, tint_b = int(10 * 0.85 + 229 * 0.15), int(10 * 0.85 + 9 * 0.15), int(12 * 0.85 + 20 * 0.15)
    
    # Check background rounded rect bounds (0 to 32 with rx=8)
    def in_rounded_rect(px, py, rx1, ry1, rx2, ry2, radius):
        if px < rx1 or px > rx2 or py < ry1 or py > ry2:
            return False
        # corners
        cx = rx1 + radius if px < rx1 + radius else (rx2 - radius if px > rx2 - radius else px)
        cy = ry1 + radius if py < ry1 + radius else (ry2 - radius if py > ry2 - radius else py)
        dist_sq = (px - cx)**2 + (py - cy)**2
        return dist_sq <= radius**2
    
    if not in_rounded_rect(nx, ny, 0, 0, 32, 32, 7.5):
        return (0, 0, 0, 0) # Transparent outside app icon
    
    # Inner film box (x=5 to 27, y=5 to 27, radius=4)
    in_inner_box = in_rounded_rect(nx, ny, 5.0, 5.0, 27.0, 27.0, 4.0)
    in_inner_hollow = in_rounded_rect(nx, ny, 6.25, 6.25, 25.75, 25.75, 3.0)
    
    if not in_inner_box:
        return (bg_r, bg_g, bg_b, 255)
    
    if not in_inner_hollow:
        # Outer stroke of film
        return (crimson_r, crimson_g, crimson_b, 255)
    
    # Inside film box
    # Check vertical lines: x=10.5 (w=1.8), x=21.5 (w=1.8)
    if (abs(nx - 10.5) <= 0.9) or (abs(nx - 21.5) <= 0.9):
        return (crimson_r, crimson_g, crimson_b, 255)
    
    # Check horizontal center line: y=16 (w=1.8)
    if abs(ny - 16.0) <= 0.9:
        return (crimson_r, crimson_g, crimson_b, 255)
    
    # Check side notches: at y=10.5 and y=21.5 for x in (5, 10.5) and x in (21.5, 27)
    if (nx <= 10.5 or nx >= 21.5):
        if abs(ny - 10.5) <= 0.85 or abs(ny - 21.5) <= 0.85:
            return (crimson_r, crimson_g, crimson_b, 255)
    
    # Fill inside frames
    return (tint_r, tint_g, tint_b, 255)

densities = {
    'mipmap-mdpi': 48,
    'mipmap-hdpi': 72,
    'mipmap-xhdpi': 96,
    'mipmap-xxhdpi': 144,
    'mipmap-xxxhdpi': 192,
}

base_res = '/home/lenovo/dev/cinelog/mobile/android/app/src/main/res'

for folder, size in densities.items():
    target_dir = os.path.join(base_res, folder)
    os.makedirs(target_dir, exist_ok=True)
    out_path = os.path.join(target_dir, 'ic_launcher.png')
    png_bytes = create_png(size, size, get_cinelog_pixel)
    with open(out_path, 'wb') as f:
        f.write(png_bytes)
    print(f"Generated {out_path} ({size}x{size})")

print("All CineLog launcher icons generated successfully!")
