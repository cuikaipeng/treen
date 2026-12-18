#!/usr/bin/env python3
"""
Finalize a Treen GitHub Release (draft or published):
1. Rename user-facing installers to explicit platform names (macos / windows / linux)
   while keeping MyGo auto-updater payloads (update-*.json, *-{darwin,windows,linux}-*.tar.gz)
   untouched so signed in-app auto-updates remain 100% intact.
2. Patch install.ps1 and SHA256SUMS so checksums and one-line installers match the new names.
3. Render and apply polished English release notes with a direct Downloads table + CHANGELOG.
"""

import argparse
import hashlib
import json
import os
import re
import subprocess
import tempfile


def run(cmd, check=True, input_text=None):
    res = subprocess.run(cmd, input=input_text, capture_output=True, text=True)
    if check and res.returncode != 0:
        raise RuntimeError(f"Command failed ({res.returncode}): {' '.join(cmd)}\n{res.stderr.strip()}")
    return res.stdout


def rename_map(ver: str) -> dict[str, str]:
    return {
        f"treen-{ver}-arm64.dmg": f"treen-{ver}-macos-arm64.dmg",
        f"treen-{ver}-amd64.dmg": f"treen-{ver}-macos-amd64.dmg",
        f"treen-setup-{ver}-amd64.exe": f"treen-{ver}-windows-amd64-setup.exe",
        f"treen-setup-{ver}-arm64.exe": f"treen-{ver}-windows-arm64-setup.exe",
        f"treen-{ver}-x86_64.AppImage": f"treen-{ver}-linux-x86_64.AppImage",
        f"treen_{ver}_amd64.deb": f"treen-{ver}-linux-amd64.deb",
        f"treen_{ver}_arm64.deb": f"treen-{ver}-linux-arm64.deb",
        f"treen-{ver}-1.x86_64.rpm": f"treen-{ver}-linux-x86_64.rpm",
        f"treen-{ver}-1.aarch64.rpm": f"treen-{ver}-linux-aarch64.rpm",
    }


def get_release_info(repo: str, tag: str) -> dict:
    # gh release view works for both draft and published releases.
    raw = run(["gh", "release", "view", tag, "--repo", repo, "--json", "databaseId,url,isDraft"])
    meta = json.loads(raw)
    rel_id = meta["databaseId"]
    # Fetch full REST release object to get numeric asset IDs & digests.
    rest = json.loads(run(["gh", "api", f"/repos/{repo}/releases/{rel_id}"]))
    return rest


def render_english_notes(repo: str, tag: str, ver: str, changelog_path: str) -> str:
    dl = f"https://github.com/{repo}/releases/download/{tag}"
    body = ""
    if os.path.exists(changelog_path):
        text = open(changelog_path, encoding="utf-8").read()
        m = re.search(rf"^##\s+\[?{re.escape(ver)}\]?[^\n]*\n(.*?)(?=^##\s+|\Z)", text, re.M | re.S)
        if m:
            body = m.group(1).strip()

    lines = [
        "## Downloads",
        "",
        "| Platform | Architecture | Installer |",
        "| :--- | :--- | :--- |",
        f"| **macOS** | Apple Silicon (M1–M4) | [treen-{ver}-macos-arm64.dmg]({dl}/treen-{ver}-macos-arm64.dmg) |",
        f"| **macOS** | Intel | [treen-{ver}-macos-amd64.dmg]({dl}/treen-{ver}-macos-amd64.dmg) |",
        f"| **Windows** | x64 (64-bit) | [treen-{ver}-windows-amd64-setup.exe]({dl}/treen-{ver}-windows-amd64-setup.exe) |",
        f"| **Windows** | ARM64 | [treen-{ver}-windows-arm64-setup.exe]({dl}/treen-{ver}-windows-arm64-setup.exe) |",
        f"| **Linux** | x86_64 | [AppImage]({dl}/treen-{ver}-linux-x86_64.AppImage) · [.deb]({dl}/treen-{ver}-linux-amd64.deb) · [.rpm]({dl}/treen-{ver}-linux-x86_64.rpm) |",
        f"| **Linux** | ARM64 | [.deb]({dl}/treen-{ver}-linux-arm64.deb) · [.rpm]({dl}/treen-{ver}-linux-aarch64.rpm) |",
        "",
    ]
    if body:
        lines += ["## What's New", "", body, ""]
    lines += [
        "## Installation Notes",
        "",
        "- **macOS**: Release builds are currently ad-hoc signed (not notarized with an Apple Developer ID). After dragging `Treen.app` into `/Applications`, run `xattr -cr /Applications/Treen.app` in Terminal if Gatekeeper blocks the first launch.",
        f"- **Windows**: Download and run `treen-{ver}-windows-amd64-setup.exe` (or `arm64` for ARM PCs).",
        "- **Linux**: Choose `.AppImage`, `.deb`, `.rpm`, `.tar.gz`, or run `install.sh`.",
        "",
    ]
    return "\n".join(lines)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--tag", required=True)
    ap.add_argument("--changelog", default="CHANGELOG.md")
    ap.add_argument("--notes-only", action="store_true")
    args = ap.parse_args()

    ver = args.tag.lstrip("v")
    rmap = rename_map(ver)

    if args.notes_only:
        print(render_english_notes(args.repo, args.tag, ver, args.changelog), end="")
        return

    rel = get_release_info(args.repo, args.tag)
    assets_by_name = {a["name"]: a for a in rel.get("assets", [])}

    # 1. Rename user-facing installers in place on GitHub Release
    for old_name, new_name in rmap.items():
        if old_name in assets_by_name:
            if new_name in assets_by_name:
                # Delete stale target before renaming to avoid conflict
                run(["gh", "api", "--method", "DELETE", f"/repos/{args.repo}/releases/assets/{assets_by_name[new_name]['id']}"])
            asset_id = assets_by_name[old_name]["id"]
            run(["gh", "api", "--method", "PATCH", f"/repos/{args.repo}/releases/assets/{asset_id}", "-f", f"name={new_name}"])
            print(f"Renamed: {old_name} -> {new_name}")

    # Refresh asset list after renames
    rel = get_release_info(args.repo, args.tag)
    assets_by_name = {a["name"]: a for a in rel.get("assets", [])}

    with tempfile.TemporaryDirectory() as tmp:
        to_upload = []
        new_ps1_sha = None

        # 2. Patch install.ps1 regex so it recognizes treen-<ver>-windows-<arch>-setup.exe
        if "install.ps1" in assets_by_name:
            run(["gh", "release", "download", args.tag, "--repo", args.repo, "-p", "install.ps1", "-D", tmp, "--clobber"])
            ps1_path = os.path.join(tmp, "install.ps1")
            ps1 = open(ps1_path, "r", encoding="utf-8").read()
            old_pat = "+ [regex]::Escape($setupPrefix) + '(\\S+)-' + $arch + '\\.exe)$'"
            new_pat = "+ 'treen-(\\S+)-windows-' + $arch + '-setup\\.exe)$'"
            if old_pat in ps1:
                ps1 = ps1.replace(old_pat, new_pat)
                with open(ps1_path, "w", encoding="utf-8", newline="") as f:
                    f.write(ps1)
                new_ps1_sha = hashlib.sha256(ps1.encode("utf-8")).hexdigest()
                to_upload.append(ps1_path)
                print("Patched install.ps1 matcher for windows-<arch>-setup.exe")

        # 3. Update SHA256SUMS with renamed filenames, patched install.ps1, and AppImage
        if "SHA256SUMS" in assets_by_name:
            run(["gh", "release", "download", args.tag, "--repo", args.repo, "-p", "SHA256SUMS", "-D", tmp, "--clobber"])
            sums_path = os.path.join(tmp, "SHA256SUMS")
            entries = {}
            for line in open(sums_path, "r", encoding="utf-8"):
                line = line.strip()
                if not line:
                    continue
                parts = line.split(None, 1)
                if len(parts) != 2:
                    continue
                digest, fname = parts[0], parts[1].lstrip("*")
                fname = rmap.get(fname, fname)
                if fname == "install.ps1" and new_ps1_sha:
                    digest = new_ps1_sha
                entries[fname] = digest

            # Add AppImage checksum if present on the release
            appimage_name = f"treen-{ver}-linux-x86_64.AppImage"
            if appimage_name in assets_by_name and appimage_name not in entries:
                gh_digest = assets_by_name[appimage_name].get("digest") or ""
                if gh_digest.startswith("sha256:"):
                    entries[appimage_name] = gh_digest.split(":", 1)[1]
                else:
                    run(["gh", "release", "download", args.tag, "--repo", args.repo, "-p", appimage_name, "-D", tmp, "--clobber"])
                    h = hashlib.sha256()
                    with open(os.path.join(tmp, appimage_name), "rb") as af:
                        for chunk in iter(lambda: af.read(1 << 20), b""):
                            h.update(chunk)
                    entries[appimage_name] = h.hexdigest()

            out_lines = [f"{entries[name]}  {name}" for name in sorted(entries.keys())]
            with open(sums_path, "w", encoding="utf-8", newline="\n") as f:
                f.write("\n".join(out_lines) + "\n")
            to_upload.append(sums_path)
            print("Updated SHA256SUMS with", len(entries), "entries")

        if to_upload:
            run(["gh", "release", "upload", args.tag, *to_upload, "--clobber", "--repo", args.repo])

        # 4. Update English release notes with Downloads table + CHANGELOG
        notes_path = os.path.join(tmp, "release-notes.md")
        notes = render_english_notes(args.repo, args.tag, ver, args.changelog)
        with open(notes_path, "w", encoding="utf-8") as f:
            f.write(notes)
        run(["gh", "release", "edit", args.tag, "--repo", args.repo, "--title", f"Treen {args.tag}", "--notes-file", notes_path])
        print("Updated English release notes for", args.tag)


if __name__ == "__main__":
    main()
