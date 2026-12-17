# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-1
- **Identifier**: ldap_dse_smb_enum_python
- **Call ID**: 3G1D1vRjNQ6u3zBIKDlPh1GdQCU

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: |-
    set +e
    echo '=== 1) LDAP anonymous bind + rootDSE via ldap3 (属性过滤) ==='
    python3 - <<'PY'
    import ldap3
    for ip in ['192.168.56.10','192.168.56.11','192.168.56.12']:
        for port in [389, 3268]:
            try:
                srv = ldap3.Server(f'ldap://{ip}:{port}', get_info=ldap3.ALL, connect_timeout=5)
                c = ldap3.Connection(srv, auto_bind=True)
                info = srv.info
                # info 是 DsaInfo 对象，属性访问
                print(f'--- {ip}:{port} ---')
                for attr in ['defaultNamingContext','rootDomainNamingContext','configNamingContext','forestFunctionality','domainFunctionality','dnsHostName','ldapServiceName','isGlobalCatalogReady','currentTime','supportedLDAPVersion','supportedSASLMechanisms']:
                    try:
                        v = getattr(info, attr, None)
                        if v is not None:
                            print(f'  {attr} = {v}')
                    except Exception as e:
                        pass
                c.unbind()
            except Exception as e:
                print(f'  {ip}:{port} ERR {type(e).__name__}: {e}')
    PY
    echo ''
    echo '=== 2) SMB anonymous login via impacket (正确 API) ==='
    python3 - <<'PY'
    from impacket.smbconnection import SMBConnection
    for ip in ['192.168.56.10','192.168.56.11','192.168.56.12','192.168.56.22','192.168.56.23']:
        try:
            s = SMBConnection(ip, ip, sess_port=445, timeout=5)
            s.login('', '')
            print(f'--- {ip} ---')
            # 修正: 字段名是 getServerOS / getServerName / getServerDomain
            for fn in ['getServerOS','getServerName','getServerDomain','getRemoteHost']:
                try:
                    v = getattr(s, fn)()
                    if v is not None:
                        print(f'  {fn}() = {v}')
                except Exception as e:
                    print(f'  {fn} err: {e}')
            s.logoff()
        except Exception as e:
            print(f'{ip} ERR {type(e).__name__}: {e}')
    PY
shell: ""
timeout: 60
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] Auto-detected linux, using bash shell
[info] Executing bash login shell with 60 seconds timeout
[info] Bash binary: bash
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_1755469867.sh
[info] Stdout(stream):
=== 1) LDAP anonymous bind + rootDSE via ldap3 (属性过滤) ===
--- 192.168.56.10:389 ---
--- 192.168.56.10:3268 ---
--- 192.168.56.11:389 ---
--- 192.168.56.11:3268 ---
--- 192.168.56.12:389 ---
--- 192.168.56.12:3268 ---

=== 2) SMB anonymous login via impacket (正确 API) ===
--- 192.168.56.10 ---
  getServerOS() = Windows 10 / Server 2019 Build 17763
  getServerName() = KINGSLANDING
  getServerDomain() = SEVENKINGDOMS
  getRemoteHost() = 192.168.56.10
--- 192.168.56.11 ---
  getServerOS() = Windows 10 / Server 2019 Build 17763
  getServerName() = WINTERFELL
  getServerDomain() = NORTH
  getRemoteHost() = 192.168.56.11
--- 192.168.56.12 ---
  getServerOS() = Windows 10 / Server 2016 Build 14393
  getServerName() = MEEREEN
  getServerDomain() = ESSOS
  getRemoteHost() = 192.168.56.12
192.168.56.22 ERR SessionError: SMB SessionError: code: 0xc0000022 - STATUS_ACCESS_DENIED - {Access Denied} A process has requested access to an object but has not been granted those access rights.
192.168.56.23 ERR SessionError: SMB SessionError: code: 0xc0000022 - STATUS_ACCESS_DENIED - {Access Denied} A process has requested access to an object but has not been granted those access rights.

[info] Execution completed in 0s
``````````

## STDERR

(empty)
