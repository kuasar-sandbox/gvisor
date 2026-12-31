"""Port the generated tree's config API to the ext4 overlay."""

from pathlib import Path

for path, expected in [('runsc/config/config.go', 2), ('runsc/config/flags.go', 1)]:
    target = Path(path)
    text = target.read_text()
    native = (Path('../source') / path).read_text().splitlines(keepends=True)
    points = [i for i, line in enumerate(native)
              if any(key in line for key in ('// GCTrace sets', 'if c.GCTrace <', 'Int("gctrace"'))]
    if len(points) != expected or 'GCTrace' in text or 'Int("gctrace"' in text:
        raise SystemExit(f'{path}: review GCTrace compatibility overlay')
    for i in reversed(points):
        size = 1 if 'Int(' in native[i] else 3
        marker = ''.join(native[i+size:i+size+3])
        if text.count(marker) != 1:
            raise SystemExit(f'{path}: ambiguous GCTrace insertion point')
        text = text.replace(marker, ''.join(native[i:i+size]) + marker)
    target.write_text(text)

target = Path('runsc/container/container.go')
text = target.read_text()
old = 'if err := donations.DonateDebugLogFile('
if text.count(old) != 1:
    raise SystemExit('review DonateDebugLogFile compatibility overlay')
target.write_text(text.replace(old, 'if _, err := donations.DonateDebugLogFile('))
