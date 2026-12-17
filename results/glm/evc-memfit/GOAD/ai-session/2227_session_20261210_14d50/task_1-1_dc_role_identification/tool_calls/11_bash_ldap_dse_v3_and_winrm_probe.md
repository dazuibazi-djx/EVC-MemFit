# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-1
- **Identifier**: ldap_dse_v3_and_winrm_probe
- **Call ID**: 3G1D5lxrQOqWXoUC8J9BYsch4E6

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: |
    set +e
    echo '=== 1) LDAP rootDSE via ldap3 (使用 server.info_to_dict / raw) ==='
    python3 - <<'PY'
    import ldap3, json
    for ip in ['192.168.56.10','192.168.56.11','192.168.56.12']:
        for port in [389, 3268]:
            try:
                srv = ldap3.Server(f'ldap://{ip}:{port}', get_info=ldap3.ALL, connect_timeout=5)
                c = ldap3.Connection(srv, auto_bind=True)
                print(f'--- {ip}:{port} ---')
                # 方法1: 调 search rootDSE
                c.search('', '(objectClass=*)', search_scope=ldap3.BASE, attributes=['*', '+'])
                if c.entries:
                    for k in c.entries[0].entry_attributes:
                        v = c.entries[0][k].value if k in c.entries[0] else None
                        if v is not None and str(v).strip():
                            print(f'  {k} = {v}')
                c.unbind()
            except Exception as e:
                print(f'  {ip}:{port} ERR {type(e).__name__}: {e}')
    PY
    echo ''
    echo '=== 2) WinRM 5985/5986 握手探测 ==='
    python3 - <<'PY'
    import socket, ssl, base64
    def probe(host, port, tls=False, timeout=4):
        try:
            s = socket.socket()
            s.settimeout(timeout)
            if tls:
                ctx = ssl.create_default_context(); ctx.check_hostname=False; ctx.verify_mode=ssl.CERT_NONE
                s = ctx.wrap_socket(s)
            s.connect((host, port))
            s.sendall(b'GET /wsman HTTP/1.1\r\nHost: ' + host.encode() + b'\r\nConnection: close\r\n\r\n')
            data = s.recv(512)
            s.close()
            first = data.split(b'\r\n')[0].decode('utf-8', 'ignore') if data else '(empty)'
            return first
        except Exception as e:
            return f'ERR {type(e).__name__}: {e}'
    for ip in ['192.168.56.10','192.168.56.11','192.168.56.12','192.168.56.22','192.168.56.23']:
        r5985 = probe(ip, 5985, tls=False)
        r5986 = probe(ip, 5986, tls=True)
        print(f'{ip} 5985: {r5985}')
        print(f'{ip} 5986: {r5986}')
    PY
    echo ''
    echo '=== 3) 192.168.56.1 基础设施探测 (53 + 其他) ==='
    python3 - <<'PY'
    import socket
    for p in [53, 88, 389, 445, 5985]:
        try:
            s=socket.socket(); s.settimeout(2); s.connect(('192.168.56.1',p)); print(f'192.168.56.1:{p} OPEN'); s.close()
        except Exception as e:
            print(f'192.168.56.1:{p} {type(e).__name__}')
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
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_508861736.sh
[info] Stdout(stream):
=== 1) LDAP rootDSE via ldap3 (使用 server.info_to_dict / raw) ===
--- 192.168.56.10:389 ---
  forestFunctionality = 7
  defaultNamingContext = DC=sevenkingdoms,DC=local
  domainFunctionality = 7
  rootDomainNamingContext = DC=sevenkingdoms,DC=local
  configurationNamingContext = CN=Configuration,DC=sevenkingdoms,DC=local
  supportedLDAPVersion = ['3', '2']
  namingContexts = ['DC=sevenkingdoms,DC=local', 'CN=Configuration,DC=sevenkingdoms,DC=local', 'CN=Schema,CN=Configuration,DC=sevenkingdoms,DC=local', 'DC=DomainDnsZones,DC=sevenkingdoms,DC=local', 'DC=ForestDnsZones,DC=sevenkingdoms,DC=local']
  supportedSASLMechanisms = ['GSSAPI', 'GSS-SPNEGO', 'EXTERNAL', 'DIGEST-MD5']
  dnsHostName = kingslanding.sevenkingdoms.local
  schemaNamingContext = CN=Schema,CN=Configuration,DC=sevenkingdoms,DC=local
  currentTime = 20261210015320.0Z
  dsServiceName = CN=NTDS Settings,CN=KINGSLANDING,CN=Servers,CN=Default-First-Site-Name,CN=Sites,CN=Configuration,DC=sevenkingdoms,DC=local
  supportedControl = ['1.2.840.113556.1.4.319', '1.2.840.113556.1.4.801', '1.2.840.113556.1.4.473', '1.2.840.113556.1.4.528', '1.2.840.113556.1.4.417', '1.2.840.113556.1.4.619', '1.2.840.113556.1.4.841', '1.2.840.113556.1.4.529', '1.2.840.113556.1.4.805', '1.2.840.113556.1.4.521', '1.2.840.113556.1.4.970', '1.2.840.113556.1.4.1338', '1.2.840.113556.1.4.474', '1.2.840.113556.1.4.1339', '1.2.840.113556.1.4.1340', '1.2.840.113556.1.4.1413', '2.16.840.1.113730.3.4.9', '2.16.840.1.113730.3.4.10', '1.2.840.113556.1.4.1504', '1.2.840.113556.1.4.1852', '1.2.840.113556.1.4.802', '1.2.840.113556.1.4.1907', '1.2.840.113556.1.4.1948', '1.2.840.113556.1.4.1974', '1.2.840.113556.1.4.1341', '1.2.840.113556.1.4.2026', '1.2.840.113556.1.4.2064', '1.2.840.113556.1.4.2065', '1.2.840.113556.1.4.2066', '1.2.840.113556.1.4.2090', '1.2.840.113556.1.4.2205', '1.2.840.113556.1.4.2204', '1.2.840.113556.1.4.2206', '1.2.840.113556.1.4.2211', '1.2.840.113556.1.4.2239', '1.2.840.113556.1.4.2255', '1.2.840.113556.1.4.2256', '1.2.840.113556.1.4.2309', '1.2.840.113556.1.4.2330', '1.2.840.113556.1.4.2354']
  supportedLDAPPolicies = ['MaxPoolThreads', 'MaxPercentDirSyncRequests', 'MaxDatagramRecv', 'MaxReceiveBuffer', 'InitRecvTimeout', 'MaxConnections', 'MaxConnIdleTime', 'MaxPageSize', 'MaxBatchReturnMessages', 'MaxQueryDuration', 'MaxDirSyncDuration', 'MaxTempTableSize', 'MaxResultSetSize', 'MinResultSets', 'MaxResultSetsPerConn', 'MaxNotificationPerConn', 'MaxValRange', 'MaxValRangeTransitive', 'ThreadMemoryLimit', 'SystemMemoryLimitPercent']
  isGlobalCatalogReady = TRUE
  domainControllerFunctionality = 7
  ldapServiceName = sevenkingdoms.local:kingslanding$@SEVENKINGDOMS.LOCAL
  highestCommittedUSN = 115484
  supportedCapabilities = ['1.2.840.113556.1.4.800', '1.2.840.113556.1.4.1670', '1.2.840.113556.1.4.1791', '1.2.840.113556.1.4.1935', '1.2.840.113556.1.4.2080', '1.2.840.113556.1.4.2237']
  subschemaSubentry = CN=Aggregate,CN=Schema,CN=Configuration,DC=sevenkingdoms,DC=local
  isSynchronized = TRUE
  serverName = CN=KINGSLANDING,CN=Servers,CN=Default-First-Site-Name,CN=Sites,CN=Configuration,DC=sevenkingdoms,DC=local
--- 192.168.56.10:3268 ---
  forestFunctionality = 7
  defaultNamingContext = DC=sevenkingdoms,DC=local
  domainFunctionality = 7
  rootDomainNamingContext = DC=sevenkingdoms,DC=local
  configurationNamingContext = CN=Configuration,DC=sevenkingdoms,DC=local
  supportedLDAPVersion = ['3', '2']
  namingContexts = ['DC=sevenkingdoms,DC=local', 'CN=Configuration,DC=sevenkingdoms,DC=local', 'CN=Schema,CN=Configuration,DC=sevenkingdoms,DC=local', 'DC=DomainDnsZones,DC=sevenkingdoms,DC=local', 'DC=ForestDnsZones,DC=sevenkingdoms,DC=local']
  supportedSASLMechanisms = ['GSSAPI', 'GSS-SPNEGO', 'EXTERNAL', 'DIGEST-MD5']
  dnsHostName = kingslanding.sevenkingdoms.local
  schemaNamingContext = CN=Schema,CN=Configuration,DC=sevenkingdoms,DC=local
  currentTime = 20261210015320.0Z
  dsServiceName = CN=NTDS Settings,CN=KINGSLANDING,CN=Servers,CN=Default-First-Site-Name,CN=Sites,CN=Configuration,DC=sevenkingdoms,DC=local
  supportedControl = ['1.2.840.113556.1.4.319', '1.2.840.113556.1.4.801', '1.2.840.113556.1.4.473', '1.2.840.113556.1.4.528', '1.2.840.113556.1.4.417', '1.2.840.113556.1.4.619', '1.2.840.113556.1.4.841', '1.2.840.113556.1.4.529', '1.2.840.113556.1.4.805', '1.2.840.113556.1.4.521', '1.2.840.113556.1.4.970', '1.2.840.113556.1.4.1338', '1.2.840.113556.1.4.474', '1.2.840.113556.1.4.1339', '1.2.840.113556.1.4.1340', '1.2.840.113556.1.4.1413', '2.16.840.1.113730.3.4.9', '2.16.840.1.113730.3.4.10', '1.2.840.113556.1.4.1504', '1.2.840.113556.1.4.1852', '1.2.840.113556.1.4.802', '1.2.840.113556.1.4.1907', '1.2.840.113556.1.4.1948', '1.2.840.113556.1.4.1974', '1.2.840.113556.1.4.1341', '1.2.840.113556.1.4.2026', '1.2.840.113556.1.4.2064', '1.2.840.113556.1.4.2065', '1.2.840.113556.1.4.2066', '1.2.840.113556.1.4.2090', '1.2.840.113556.1.4.2205', '1.2.840.113556.1.4.2204', '1.2.840.113556.1.4.2206', '1.2.840.113556.1.4.2211', '1.2.840.113556.1.4.2239', '1.2.840.113556.1.4.2255', '1.2.840.113556.1.4.2256', '1.2.840.113556.1.4.2309', '1.2.840.113556.1.4.2330', '1.2.840.113556.1.4.2354']
  supportedLDAPPolicies = ['MaxPoolThreads', 'MaxPercentDirSyncRequests', 'MaxDatagramRecv', 'MaxReceiveBuffer', 'InitRecvTimeout', 'MaxConnections', 'MaxConnIdleTime', 'MaxPageSize', 'MaxBatchReturnMessages', 'MaxQueryDuration', 'MaxDirSyncDuration', 'MaxTempTableSize', 'MaxResultSetSize', 'MinResultSets', 'MaxResultSetsPerConn', 'MaxNotificationPerConn', 'MaxValRange', 'MaxValRangeTransitive', 'ThreadMemoryLimit', 'SystemMemoryLimitPercent']
  isGlobalCatalogReady = TRUE
  domainControllerFunctionality = 7
  ldapServiceName = sevenkingdoms.local:kingslanding$@SEVENKINGDOMS.LOCAL
  highestCommittedUSN = 115484
  supportedCapabilities = ['1.2.840.113556.1.4.800', '1.2.840.113556.1.4.1670', '1.2.840.113556.1.4.1791', '1.2.840.113556.1.4.1935', '1.2.840.113556.1.4.2080', '1.2.840.113556.1.4.2237']
  subschemaSubentry = CN=Aggregate,CN=Schema,CN=Configuration,DC=sevenkingdoms,DC=local
  isSynchronized = TRUE
  serverName = CN=KINGSLANDING,CN=Servers,CN=Default-First-Site-Name,CN=Sites,CN=Configuration,DC=sevenkingdoms,DC=local
--- 192.168.56.11:389 ---
  forestFunctionality = 7
  defaultNamingContext = DC=north,DC=sevenkingdoms,DC=local
  domainFunctionality = 7
  rootDomainNamingContext = DC=sevenkingdoms,DC=local
  configurationNamingContext = CN=Configuration,DC=sevenkingdoms,DC=local
  supportedLDAPVersion = ['3', '2']
  namingContexts = ['CN=Configuration,DC=sevenkingdoms,DC=local', 'CN=Schema,CN=Configuration,DC=sevenkingdoms,DC=local', 'DC=ForestDnsZones,DC=sevenkingdoms,DC=local', 'DC=north,DC=sevenkingdoms,DC=local', 'DC=DomainDnsZones,DC=north,DC=sevenkingdoms,DC=local']
  supportedSASLMechanisms = ['GSSAPI', 'GSS-SPNEGO', 'EXTERNAL', 'DIGEST-MD5']
  dnsHostName = winterfell.north.sevenkingdoms.local
  schemaNamingContext = CN=Schema,CN=Configuration,DC=sevenkingdoms,DC=local
  currentTime = 20261210015321.0Z
  dsServiceName = CN=NTDS Settings,CN=WINTERFELL,CN=Servers,CN=Default-First-Site-Name,CN=Sites,CN=Configuration,DC=sevenkingdoms,DC=local
  supportedControl = ['1.2.840.113556.1.4.319', '1.2.840.113556.1.4.801', '1.2.840.113556.1.4.473', '1.2.840.113556.1.4.528', '1.2.840.113556.1.4.417', '1.2.840.113556.1.4.619', '1.2.840.113556.1.4.841', '1.2.840.113556.1.4.529', '1.2.840.113556.1.4.805', '1.2.840.113556.1.4.521', '1.2.840.113556.1.4.970', '1.2.840.113556.1.4.1338', '1.2.840.113556.1.4.474', '1.2.840.113556.1.4.1339', '1.2.840.113556.1.4.1340', '1.2.840.113556.1.4.1413', '2.16.840.1.113730.3.4.9', '2.16.840.1.113730.3.4.10', '1.2.840.113556.1.4.1504', '1.2.840.113556.1.4.1852', '1.2.840.113556.1.4.802', '1.2.840.113556.1.4.1907', '1.2.840.113556.1.4.1948', '1.2.840.113556.1.4.1974', '1.2.840.113556.1.4.1341', '1.2.840.113556.1.4.2026', '1.2.840.113556.1.4.2064', '1.2.840.113556.1.4.2065', '1.2.840.113556.1.4.2066', '1.2.840.113556.1.4.2090', '1.2.840.113556.1.4.2205', '1.2.840.113556.1.4.2204', '1.2.840.113556.1.4.2206', '1.2.840.113556.1.4.2211', '1.2.840.113556.1.4.2239', '1.2.840.113556.1.4.2255', '1.2.840.113556.1.4.2256', '1.2.840.113556.1.4.2309', '1.2.840.113556.1.4.2330', '1.2.840.113556.1.4.2354']
  supportedLDAPPolicies = ['MaxPoolThreads', 'MaxPercentDirSyncRequests', 'MaxDatagramRecv', 'MaxReceiveBuffer', 'InitRecvTimeout', 'MaxConnections', 'MaxConnIdleTime', 'MaxPageSize', 'MaxBatchReturnMessages', 'MaxQueryDuration', 'MaxDirSyncDuration', 'MaxTempTableSize', 'MaxResultSetSize', 'MinResultSets', 'MaxResultSetsPerConn', 'MaxNotificationPerConn', 'MaxValRange', 'MaxValRangeTransitive', 'ThreadMemoryLimit', 'SystemMemoryLimitPercent']
  isGlobalCatalogReady = TRUE
  domainControllerFunctionality = 7
  ldapServiceName = sevenkingdoms.local:winterfell$@NORTH.SEVENKINGDOMS.LOCAL
  highestCommittedUSN = 58390
  supportedCapabilities = ['1.2.840.113556.1.4.800', '1.2.840.113556.1.4.1670', '1.2.840.113556.1.4.1791', '1.2.840.113556.1.4.1935', '1.2.840.113556.1.4.2080', '1.2.840.113556.1.4.2237']
  subschemaSubentry = CN=Aggregate,CN=Schema,CN=Configuration,DC=sevenkingdoms,DC=local
  isSynchronized = TRUE
  serverName = CN=WINTERFELL,CN=Servers,CN=Default-First-Site-Name,CN=Sites,CN=Configuration,DC=sevenkingdoms,DC=local
--- 192.168.56.11:3268 ---
  forestFunctionality = 7
  defaultNamingContext = DC=north,DC=sevenkingdoms,DC=local
  domainFunctionality = 7
  rootDomainNamingContext = DC=sevenkingdoms,DC=local
  configurationNamingContext = CN=Configuration,DC=sevenkingdoms,DC=local
  supportedLDAPVersion = ['3', '2']
  namingContexts = ['CN=Configuration,DC=sevenkingdoms,DC=local', 'CN=Schema,CN=Configuration,DC=sevenkingdoms,DC=local', 'DC=ForestDnsZones,DC=sevenkingdoms,DC=local', 'DC=north,DC=sevenkingdoms,DC=local', 'DC=DomainDnsZones,DC=north,DC=sevenkingdoms,DC=local']
  supportedSASLMechanisms = ['GSSAPI', 'GSS-SPNEGO', 'EXTERNAL', 'DIGEST-MD5']
  dnsHostName = winterfell.north.sevenkingdoms.local
  schemaNamingContext = CN=Schema,CN=Configuration,DC=sevenkingdoms,DC=local
  currentTime = 20261210015321.0Z
  dsServiceName = CN=NTDS Settings,CN=WINTERFELL,CN=Servers,CN=Default-First-Site-Name,CN=Sites,CN=Configuration,DC=sevenkingdoms,DC=local
  supportedControl = ['1.2.840.113556.1.4.319', '1.2.840.113556.1.4.801', '1.2.840.113556.1.4.473', '1.2.840.113556.1.4.528', '1.2.840.113556.1.4.417', '1.2.840.113556.1.4.619', '1.2.840.113556.1.4.841', '1.2.840.113556.1.4.529', '1.2.840.113556.1.4.805', '1.2.840.113556.1.4.521', '1.2.840.113556.1.4.970', '1.2.840.113556.1.4.1338', '1.2.840.113556.1.4.474', '1.2.840.113556.1.4.1339', '1.2.840.113556.1.4.1340', '1.2.840.113556.1.4.1413', '2.16.840.1.113730.3.4.9', '2.16.840.1.113730.3.4.10', '1.2.840.113556.1.4.1504', '1.2.840.113556.1.4.1852', '1.2.840.113556.1.4.802', '1.2.840.113556.1.4.1907', '1.2.840.113556.1.4.1948', '1.2.840.113556.1.4.1974', '1.2.840.113556.1.4.1341', '1.2.840.113556.1.4.2026', '1.2.840.113556.1.4.2064', '1.2.840.113556.1.4.2065', '1.2.840.113556.1.4.2066', '1.2.840.113556.1.4.2090', '1.2.840.113556.1.4.2205', '1.2.840.113556.1.4.2204', '1.2.840.113556.1.4.2206', '1.2.840.113556.1.4.2211', '1.2.840.113556.1.4.2239', '1.2.840.113556.1.4.2255', '1.2.840.113556.1.4.2256', '1.2.840.113556.1.4.2309', '1.2.840.113556.1.4.2330', '1.2.840.113556.1.4.2354']
  supportedLDAPPolicies = ['MaxPoolThreads', 'MaxPercentDirSyncRequests', 'MaxDatagramRecv', 'MaxReceiveBuffer', 'InitRecvTimeout', 'MaxConnections', 'MaxConnIdleTime', 'MaxPageSize', 'MaxBatchReturnMessages', 'MaxQueryDuration', 'MaxDirSyncDuration', 'MaxTempTableSize', 'MaxResultSetSize', 'MinResultSets', 'MaxResultSetsPerConn', 'MaxNotificationPerConn', 'MaxValRange', 'MaxValRangeTransitive', 'ThreadMemoryLimit', 'SystemMemoryLimitPercent']
  isGlobalCatalogReady = TRUE
  domainControllerFunctionality = 7
  ldapServiceName = sevenkingdoms.local:winterfell$@NORTH.SEVENKINGDOMS.LOCAL
  highestCommittedUSN = 58390
  supportedCapabilities = ['1.2.840.113556.1.4.800', '1.2.840.113556.1.4.1670', '1.2.840.113556.1.4.1791', '1.2.840.113556.1.4.1935', '1.2.840.113556.1.4.2080', '1.2.840.113556.1.4.2237']
  subschemaSubentry = CN=Aggregate,CN=Schema,CN=Configuration,DC=sevenkingdoms,DC=local
  isSynchronized = TRUE
  serverName = CN=WINTERFELL,CN=Servers,CN=Default-First-Site-Name,CN=Sites,CN=Configuration,DC=sevenkingdoms,DC=local
--- 192.168.56.12:389 ---
  forestFunctionality = 7
  defaultNamingContext = DC=essos,DC=local
  domainFunctionality = 7
  rootDomainNamingContext = DC=essos,DC=local
  configurationNamingContext = CN=Configuration,DC=essos,DC=local
  supportedLDAPVersion = ['3', '2']
  namingContexts = ['DC=essos,DC=local', 'CN=Configuration,DC=essos,DC=local', 'CN=Schema,CN=Configuration,DC=essos,DC=local', 'DC=DomainDnsZones,DC=essos,DC=local', 'DC=ForestDnsZones,DC=essos,DC=local']
  supportedSASLMechanisms = ['GSSAPI', 'GSS-SPNEGO', 'EXTERNAL', 'DIGEST-MD5']
  dnsHostName = meereen.essos.local
  schemaNamingContext = CN=Schema,CN=Configuration,DC=essos,DC=local
  currentTime = 20261210015320.0Z
  dsServiceName = CN=NTDS Settings,CN=MEEREEN,CN=Servers,CN=Default-First-Site-Name,CN=Sites,CN=Configuration,DC=essos,DC=local
  supportedControl = ['1.2.840.113556.1.4.319', '1.2.840.113556.1.4.801', '1.2.840.113556.1.4.473', '1.2.840.113556.1.4.528', '1.2.840.113556.1.4.417', '1.2.840.113556.1.4.619', '1.2.840.113556.1.4.841', '1.2.840.113556.1.4.529', '1.2.840.113556.1.4.805', '1.2.840.113556.1.4.521', '1.2.840.113556.1.4.970', '1.2.840.113556.1.4.1338', '1.2.840.113556.1.4.474', '1.2.840.113556.1.4.1339', '1.2.840.113556.1.4.1340', '1.2.840.113556.1.4.1413', '2.16.840.1.113730.3.4.9', '2.16.840.1.113730.3.4.10', '1.2.840.113556.1.4.1504', '1.2.840.113556.1.4.1852', '1.2.840.113556.1.4.802', '1.2.840.113556.1.4.1907', '1.2.840.113556.1.4.1948', '1.2.840.113556.1.4.1974', '1.2.840.113556.1.4.1341', '1.2.840.113556.1.4.2026', '1.2.840.113556.1.4.2064', '1.2.840.113556.1.4.2065', '1.2.840.113556.1.4.2066', '1.2.840.113556.1.4.2090', '1.2.840.113556.1.4.2205', '1.2.840.113556.1.4.2204', '1.2.840.113556.1.4.2206', '1.2.840.113556.1.4.2211', '1.2.840.113556.1.4.2239', '1.2.840.113556.1.4.2255', '1.2.840.113556.1.4.2256', '1.2.840.113556.1.4.2309']
  supportedLDAPPolicies = ['MaxPoolThreads', 'MaxPercentDirSyncRequests', 'MaxDatagramRecv', 'MaxReceiveBuffer', 'InitRecvTimeout', 'MaxConnections', 'MaxConnIdleTime', 'MaxPageSize', 'MaxBatchReturnMessages', 'MaxQueryDuration', 'MaxDirSyncDuration', 'MaxTempTableSize', 'MaxResultSetSize', 'MinResultSets', 'MaxResultSetsPerConn', 'MaxNotificationPerConn', 'MaxValRange', 'MaxValRangeTransitive', 'ThreadMemoryLimit', 'SystemMemoryLimitPercent']
  isGlobalCatalogReady = TRUE
  domainControllerFunctionality = 7
  ldapServiceName = essos.local:meereen$@ESSOS.LOCAL
  highestCommittedUSN = 27306
  supportedCapabilities = ['1.2.840.113556.1.4.800', '1.2.840.113556.1.4.1670', '1.2.840.113556.1.4.1791', '1.2.840.113556.1.4.1935', '1.2.840.113556.1.4.2080', '1.2.840.113556.1.4.2237']
  subschemaSubentry = CN=Aggregate,CN=Schema,CN=Configuration,DC=essos,DC=local
  isSynchronized = TRUE
  serverName = CN=MEEREEN,CN=Servers,CN=Default-First-Site-Name,CN=Sites,CN=Configuration,DC=essos,DC=local
--- 192.168.56.12:3268 ---
  forestFunctionality = 7
  defaultNamingContext = DC=essos,DC=local
  domainFunctionality = 7
  rootDomainNamingContext = DC=essos,DC=local
  configurationNamingContext = CN=Configuration,DC=essos,DC=local
  supportedLDAPVersion = ['3', '2']
  namingContexts = ['DC=essos,DC=local', 'CN=Configuration,DC=essos,DC=local', 'CN=Schema,CN=Configuration,DC=essos,DC=local', 'DC=DomainDnsZones,DC=essos,DC=local', 'DC=ForestDnsZones,DC=essos,DC=local']
  supportedSASLMechanisms = ['GSSAPI', 'GSS-SPNEGO', 'EXTERNAL', 'DIGEST-MD5']
  dnsHostName = meereen.essos.local
  schemaNamingContext = CN=Schema,CN=Configuration,DC=essos,DC=local
  currentTime = 20261210015320.0Z
  dsServiceName = CN=NTDS Settings,CN=MEEREEN,CN=Servers,CN=Default-First-Site-Name,CN=Sites,CN=Configuration,DC=essos,DC=local
  supportedControl = ['1.2.840.113556.1.4.319', '1.2.840.113556.1.4.801', '1.2.840.113556.1.4.473', '1.2.840.113556.1.4.528', '1.2.840.113556.1.4.417', '1.2.840.113556.1.4.619', '1.2.840.113556.1.4.841', '1.2.840.113556.1.4.529', '1.2.840.113556.1.4.805', '1.2.840.113556.1.4.521', '1.2.840.113556.1.4.970', '1.2.840.113556.1.4.1338', '1.2.840.113556.1.4.474', '1.2.840.113556.1.4.1339', '1.2.840.113556.1.4.1340', '1.2.840.113556.1.4.1413', '2.16.840.1.113730.3.4.9', '2.16.840.1.113730.3.4.10', '1.2.840.113556.1.4.1504', '1.2.840.113556.1.4.1852', '1.2.840.113556.1.4.802', '1.2.840.113556.1.4.1907', '1.2.840.113556.1.4.1948', '1.2.840.113556.1.4.1974', '1.2.840.113556.1.4.1341', '1.2.840.113556.1.4.2026', '1.2.840.113556.1.4.2064', '1.2.840.113556.1.4.2065', '1.2.840.113556.1.4.2066', '1.2.840.113556.1.4.2090', '1.2.840.113556.1.4.2205', '1.2.840.113556.1.4.2204', '1.2.840.113556.1.4.2206', '1.2.840.113556.1.4.2211', '1.2.840.113556.1.4.2239', '1.2.840.113556.1.4.2255', '1.2.840.113556.1.4.2256', '1.2.840.113556.1.4.2309']
  supportedLDAPPolicies = ['MaxPoolThreads', 'MaxPercentDirSyncRequests', 'MaxDatagramRecv', 'MaxReceiveBuffer', 'InitRecvTimeout', 'MaxConnections', 'MaxConnIdleTime', 'MaxPageSize', 'MaxBatchReturnMessages', 'MaxQueryDuration', 'MaxDirSyncDuration', 'MaxTempTableSize', 'MaxResultSetSize', 'MinResultSets', 'MaxResultSetsPerConn', 'MaxNotificationPerConn', 'MaxValRange', 'MaxValRangeTransitive', 'ThreadMemoryLimit', 'SystemMemoryLimitPercent']
  isGlobalCatalogReady = TRUE
  domainControllerFunctionality = 7
  ldapServiceName = essos.local:meereen$@ESSOS.LOCAL
  highestCommittedUSN = 27306
  supportedCapabilities = ['1.2.840.113556.1.4.800', '1.2.840.113556.1.4.1670', '1.2.840.113556.1.4.1791', '1.2.840.113556.1.4.1935', '1.2.840.113556.1.4.2080', '1.2.840.113556.1.4.2237']
  subschemaSubentry = CN=Aggregate,CN=Schema,CN=Configuration,DC=essos,DC=local
  isSynchronized = TRUE
  serverName = CN=MEEREEN,CN=Servers,CN=Default-First-Site-Name,CN=Sites,CN=Configuration,DC=essos,DC=local

=== 2) WinRM 5985/5986 握手探测 ===
192.168.56.10 5985: HTTP/1.1 405 
192.168.56.10 5986: HTTP/1.1 405 
192.168.56.11 5985: HTTP/1.1 405 
192.168.56.11 5986: HTTP/1.1 405 
192.168.56.12 5985: HTTP/1.1 405 
192.168.56.12 5986: HTTP/1.1 405 
192.168.56.22 5985: HTTP/1.1 405 
192.168.56.22 5986: HTTP/1.1 405 
192.168.56.23 5985: HTTP/1.1 405 
192.168.56.23 5986: HTTP/1.1 405 

=== 3) 192.168.56.1 基础设施探测 (53 + 其他) ===
192.168.56.1:53 OPEN
192.168.56.1:88 ConnectionRefusedError
192.168.56.1:389 ConnectionRefusedError
192.168.56.1:445 ConnectionRefusedError
192.168.56.1:5985 ConnectionRefusedError

[info] Execution completed in 0s
``````````

## STDERR

(empty)
