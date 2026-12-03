#!/usr/bin/env python3
"""Execute every Go example in the README and documentation."""

import re
import subprocess
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SCRATCH = ROOT / ".amp/in/orb-backup"
SCRATCH.mkdir(parents=True, exist_ok=True)
count = 0
with tempfile.TemporaryDirectory(dir=SCRATCH) as directory:
    for path in [ROOT / "README.md", *sorted((ROOT / "docs").glob("*.md"))]:
        for index, code in enumerate(re.findall(r"```go\n(.*?)```", path.read_text(encoding="utf-8"), re.S)):
            example = Path(directory) / f"example_{count}.go"
            program = code.replace("package examples", "package main", 1)
            program += '''
func main() {
    result, err := render()
    if err != nil {
        panic(err)
    }
    if len(result) == 0 {
        panic("render returned empty output")
    }
}
'''
            example.write_text(program, encoding="utf-8", newline="\n")
            subprocess.run(["go", "run", str(example)], cwd=ROOT, check=True, stdout=subprocess.DEVNULL)
            print(f"Passed {path.relative_to(ROOT)} example {index + 1}")
            count += 1
if not count:
    raise SystemExit("No Go examples found")
print(f"Passed {count} documentation examples")
