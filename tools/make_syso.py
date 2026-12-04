# Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

import os
import struct

RT_ICON = 3
RT_GROUP_ICON = 14
IMAGE_FILE_MACHINE_AMD64 = 0x8664
IMAGE_REL_AMD64_ADDR32NB = 0x0003
IMAGE_SCN_CNT_INITIALIZED_DATA = 0x00000040
IMAGE_SCN_MEM_READ = 0x40000000


def read_ico(path):
    """Returns (entries, images); entries are the 14-byte ICONDIRENTRY heads."""
    with open(path, "rb") as f:
        blob = f.read()
    reserved, kind, count = struct.unpack_from("<HHH", blob, 0)
    if reserved != 0 or kind != 1:
        raise SystemExit("not an .ico file: %s" % path)
    entries, images = [], []
    for i in range(count):
        head = struct.unpack_from("<BBBBHHII", blob, 6 + i * 16)
        size, offset = head[6], head[7]
        entries.append(head[:6])
        images.append(blob[offset:offset + size])
    return entries, images


def resource_dir(entries, characteristics=0):
    """A resource directory table whose entries are (id, offset, is_dir)."""
    out = struct.pack("<IIHHHH", characteristics, 0, 0, 0, 0, len(entries))
    for ident, offset, is_dir in entries:
        out += struct.pack("<II", ident, offset | (0x80000000 if is_dir else 0))
    return out


def build_rsrc(icons, group):
    """Returns (section bytes, [offsets of the RVA fields])."""
    DIR = 16
    ENT = 8
    DATA_ENTRY = 16

    ids = list(range(1, len(icons) + 1))
    names = len(ids) + 1
    size_l1 = DIR + 2 * ENT
    size_l2 = names * DIR + names * ENT
    size_l3 = 0
    data_start = size_l1 + size_l2 + size_l3
    entries_start = data_start
    blobs = icons + [group]
    data_entries_size = len(blobs) * DATA_ENTRY
    raw_start = entries_start + data_entries_size

    offsets, at = [], raw_start
    for b in blobs:
        offsets.append(at)
        at += (len(b) + 7) & ~7
    total = at

    l2_at = size_l1
    icon_dirs, group_dirs = [], []
    cursor = l2_at
    for i, _ in enumerate(icons):
        icon_dirs.append(cursor)
        cursor += DIR + ENT
    group_dirs.append(cursor)
    cursor += DIR + ENT

    out = resource_dir([(RT_ICON, l2_at, True), (RT_GROUP_ICON, group_dirs[0] - ENT * 0, True)])
    out = resource_dir([(RT_ICON, size_l1, True), (RT_GROUP_ICON, group_dirs[0], True)])

    icon_name_dir = resource_dir([(i, 0, True) for i in ids])
    lang_at = size_l1 + DIR + len(ids) * ENT
    icon_lang_offsets = []
    cursor = lang_at
    for _ in ids:
        icon_lang_offsets.append(cursor)
        cursor += DIR + ENT
    icon_name_dir = resource_dir([(ids[i], icon_lang_offsets[i], True) for i in range(len(ids))])

    group_name_dir_at = cursor
    group_lang_at = group_name_dir_at + DIR + ENT

    out = resource_dir([(RT_ICON, size_l1, True), (RT_GROUP_ICON, group_name_dir_at, True)])
    out += icon_name_dir

    data_entry_at = group_lang_at + DIR + ENT
    rva_fields = []
    for i, _ in enumerate(ids):
        out += resource_dir([(0x0409, data_entry_at + i * DATA_ENTRY, False)])
    out += resource_dir([(1, group_lang_at, True)])
    out += resource_dir([(0x0409, data_entry_at + len(ids) * DATA_ENTRY, False)])

    raw_at = data_entry_at + len(blobs) * DATA_ENTRY
    raw_offsets, at = [], raw_at
    for b in blobs:
        raw_offsets.append(at)
        at += (len(b) + 7) & ~7
    total = at

    for i, b in enumerate(blobs):
        rva_fields.append(len(out))
        out += struct.pack("<IIII", raw_offsets[i], len(b), 0, 0)
    for i, b in enumerate(blobs):
        assert len(out) == raw_offsets[i], (len(out), raw_offsets[i])
        out += b + b"\0" * (((len(b) + 7) & ~7) - len(b))
    assert len(out) == total
    return out, rva_fields


def build_group(entries, ids):
    out = struct.pack("<HHH", 0, 1, len(entries))
    for i, e in enumerate(entries):
        w, h, colours, reserved, planes, bits = e
        out += struct.pack("<BBBBHHIH", w, h, colours, reserved, planes, bits, 0, ids[i])
    return out


def main():
    root = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
    ico = os.path.join(root, "assets", "icon", "dxclash.ico")
    entries, images = read_ico(ico)
    ids = list(range(1, len(images) + 1))
    group = struct.pack("<HHH", 0, 1, len(entries))
    for i, e in enumerate(entries):
        w, h, colours, reserved, planes, bits = e
        group += struct.pack("<BBBBHHIH", w, h, colours, reserved, planes, bits,
                             len(images[i]), ids[i])

    rsrc, rva_fields = build_rsrc(images, group)

    nrelocs = len(rva_fields)
    header_size = 20
    section_header_size = 40
    data_at = header_size + section_header_size
    relocs_at = data_at + len(rsrc)
    symbols_at = relocs_at + nrelocs * 10

    out = struct.pack("<HHIIIHH", IMAGE_FILE_MACHINE_AMD64, 1, 0, symbols_at, 1, 0, 0)
    out += struct.pack("<8sIIIIIIHHI", b".rsrc\0\0\0", 0, 0, len(rsrc), data_at,
                       relocs_at, 0, nrelocs, 0,
                       IMAGE_SCN_CNT_INITIALIZED_DATA | IMAGE_SCN_MEM_READ)
    out += rsrc
    for off in rva_fields:
        out += struct.pack("<IIH", off, 0, IMAGE_REL_AMD64_ADDR32NB)
    out += struct.pack("<8sIhHBB", b".rsrc\0\0\0", 0, 1, 0, 3, 0)
    out += struct.pack("<I", 4) + b"\0" * 4

    dst = os.path.join(root, "rsrc_windows_amd64.syso")
    with open(dst, "wb") as f:
        f.write(out)
    print("wrote %s (%d icons, %d bytes)" % (os.path.basename(dst), len(images), len(out)))


if __name__ == "__main__":
    main()