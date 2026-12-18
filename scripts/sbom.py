import json
import subprocess
import sys
from pathlib import Path


def go_components(binary):
    metadata = subprocess.check_output(["go", "version", "-m", binary], text=True)
    lines = metadata.splitlines()
    yield {"type": "library", "name": "Go stdlib", "version": lines[0].split()[-1]}

    for line in lines[1:]:
        fields = line.split()
        if fields and fields[0] == "dep":
            yield {"type": "library", "name": fields[1], "version": fields[2],
                   "purl": f"pkg:golang/{fields[1]}@{fields[2]}"}


def web_components():
    packages = json.loads(Path("web/package-lock.json").read_text())["packages"]
    for path, package in sorted(packages.items()):
        if not path or package.get("dev"):
            continue

        name = path.split("node_modules/")[-1]
        version = package["version"]
        yield {"type": "library", "name": name, "version": version,
               "purl": f"pkg:npm/{name}@{version}"}


def inventory(binary):
    version = subprocess.check_output([binary, "--version"], text=True).split()[-1]
    return {
        "bomFormat": "CycloneDX",
        "specVersion": "1.5",
        "version": 1,
        "metadata": {"component": {"type": "application", "name": "flowspec", "version": version}},
        "components": [*go_components(binary), *web_components()],
    }


if __name__ == "__main__":
    print(json.dumps(inventory(sys.argv[1]), indent=2))
