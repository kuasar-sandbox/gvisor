"""Read the first MF metadata protobuf in pages_meta.img, then field 50001.
Each tuple is (app_stream_offset, length, mf_offset, parent_stream_offset).
A negative parent_stream_offset is local (-1) or captured VVAR (-2).
"""
import struct

def _varint(data, at, end):
    n = 0
    for shift in range(0, 70, 7):
        if at >= end:
            raise ValueError('short protobuf varint')
        b = data[at]
        at += 1
        n |= (b & 127) << shift
        if b < 128:
            if n >= 1 << 64:
                raise ValueError('integer overflow')
            return n, at
    raise ValueError('invalid varint')

def parse(data):
    if len(data) < 8:
        raise ValueError('missing application memory metadata')
    end = 8 + struct.unpack_from('<Q', data)[0]
    if end > len(data):
        raise ValueError('short application memory metadata')
    pos = 8
    blob = None
    while pos < end:
        tag, pos = _varint(data, pos, end)
        wire = tag & 7
        if tag < 8:
            raise ValueError('bad protobuf tag')
        if wire == 0:
            _, pos = _varint(data, pos, end)
        elif wire in (1,5):
            pos += 8 if wire == 1 else 4
        elif wire == 2:
            n, pos = _varint(data, pos, end)
            if tag >> 3 == 50001:
                if blob is not None:
                    raise ValueError('duplicate retained MF map')
                blob = data[pos:pos+n]
            pos += n
        else:
            raise ValueError('unexpected wire type')
        if pos > end:
            raise ValueError('truncated field')
    if blob is None or len(blob) < 24:
        raise ValueError('missing retained MF map')
    magic,count,unit = struct.unpack_from('<8sQQ', blob)
    if magic != b'K2MAP001' or unit not in (4096,16384,65536) or len(blob) != 24+count*32+unit:
        raise ValueError('bad retained MF map header')
    records = list(struct.iter_unpack('<QQQq',blob[24:-unit]))
    stream_end = mf_end = vvar_count = 0
    for stream, size, mf, parent in records:
        if (stream != stream_end or not size or size % unit or mf % unit
                or mf < mf_end or mf+size > (1<<63) or parent < -2):
            raise ValueError('bad record range')
        if parent >= 0 and (parent % unit or parent+size > (1<<63)):
            raise ValueError('bad parent offset')
        if parent == -2:
            if size != unit:
                raise ValueError('bad VVAR size')
            vvar_count += 1
        stream_end += size
        mf_end = mf+size
    if vvar_count != 1:
        raise ValueError('bad VVAR record count')
    return records,bytes(blob[-unit:])

