from pathlib import Path
for p,key in [('runsc/config/config.go','GCTrace'), ('runsc/config/flags.go','gctrace')]:
    f=Path(p)
    s=f.read_text()
    native=(Path('../source')/p).read_text().splitlines(keepends=True)
    for i,line in reversed(list(enumerate(native))):
        if ('// GCTrace sets' in line or 'if c.GCTrace <' in line or 'Int("gctrace"' in line):
            k=3 if 'Int(' not in line else 1
            marker=''.join(native[i+k:i+k+3])
            assert s.count(marker)==1,(i,marker)
            s=s.replace(marker, ''.join(native[i:i+k])+marker)
    f.write_text(s)
f=Path('runsc/container/container.go')
f.write_text(f.read_text().replace('if err := donations.DonateDebugLogFile(', 'if _, err := donations.DonateDebugLogFile('))