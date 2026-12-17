# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Call ID**: 3N6JwDodNcvKaRIXm735K3e4Rbp
- **Identifier**: ldap_rootdse_explicit

## Parameters

### Parsed Parameters (YAML)

``````````yaml
accepted-exit-codes: "0"
accepted_exit_codes: ""
command: |-
    python3 - <<'PY'
    from ldap3 import Server, Connection, BASE, ALL
    for ip in ['192.168.56.10','192.168.56.11','192.168.56.12']:
        print('='*25, ip)
        try:
            s=Server(ip, port=389, get_info=None, connect_timeout=8)
            c=Connection(s, receive_timeout=8)
            print(' bind:', c.bind())
            ok=c.search(search_base='', search_filter='(objectClass=*)', search_scope=BASE, attributes=['*'])
            print(' search_ok:', ok, 'entries:', len(c.entries))
            for e in c.entries:
                for a in e.entry_attributes:
                    v=e[a].value
                    if isinstance(v,list): v=[str(x) for x in v][:6]
                    print(f'   {a}: {v}')
            c.unbind()
        except Exception as e:
            print(' ERROR', type(e).__name__, e)
    PY
runtime_id: ccc166f6-9330-4867-993e-9ea64b33c2e7
shell: ""
timeout: 90
``````````

## Execution Result Preview

``````````
RESULT:
{
  "accepted_exit_codes": [
    0
  ],
  "duration_ms": 204,
  "exit_code": 0,
  "exit_code_accepted": true,
  "exit_code_available": true,
  "process_completed": true,
  "process_started": true,
  "shell": "bash",
  "termination_reason": "exit",
  "timed_out": false
}

OBSERVATIONS:
[info] Auto-detected linux, using bash shell
[info] Executing bash login shell with 90 seconds timeout
[info] Stdout(stream):
========================= 192.168.56.10
 bind: True
 search_ok: True entries: 1
   configurationNamingContext: CN=Configuration,DC=sevenkingdoms,DC=local
   forestFunctionality: 7
   ldapServiceName: sevenkingdoms.local:kingslanding$@SEVENKINGDOMS.LOCAL
   currentTime: 20261206125702.0Z
   supportedSASLMechanisms: ['GSSAPI', 'GSS-SPNEGO', 'EXTERNAL', 'DIGEST-MD5']
   serverName: CN=KINGSLANDING,CN=Servers,CN=Default-First-Site-Name,CN=Sites,CN=Configuration,DC=sevenkingdoms,DC=local
   dnsHostName: kingslanding.sevenkingdoms.local
   isGlobalCatalogReady: TRUE
   domainFunctionality: 7
   supportedLDAPPolicies: ['MaxPoolThreads', 'MaxPercentDirSyncRequests', 'MaxDatagramRecv', 'MaxReceiveBuffer', 'InitRecvTimeout', 'MaxConnections']
   dsServiceName: CN=NTDS Settings,CN=KINGSLANDING,CN=Servers,CN=Default-First-Site-Name,CN=Sites,CN=Configuration,DC=sevenkingdoms,DC=local
   rootDomainNamingContext: DC=sevenkingdoms,DC=local
   supportedLDAPVersion: ['3', '2']
   defaultNamingContext: DC=sevenkingdoms,DC=local
   subschemaSubentry: CN=Aggregate,CN=Schema,CN=Configuration,DC=sevenkingdoms,DC=local
   highestCommittedUSN: 598058
   namingContexts: ['DC=sevenkingdoms,DC=local', 'CN=Configuration,DC=sevenkingdoms,DC=local', 'CN=Schema,CN=Configuration,DC=sevenkingdoms,DC=local', 'DC=DomainDnsZones,DC=sevenkingdoms,DC=local', 'DC=ForestDnsZones,DC=sevenkingdoms,DC=local']
   supportedCapabilities: ['1.2.840.113556.1.4.800', '1.2.840.113556.1.4.1670', '1.2.840.113556.1.4.1791', '1.2.840.113556.1.4.1935', '1.2.840.113556.1.4.2080', '1.2.840.113556.1.4.2237']
   domainControllerFunctionality: 7
   schemaNamingContext: CN=Schema,CN=Configuration,DC=sevenkingdoms,DC=local
   isSynchronized: TRUE
   supportedControl: ['1.2.840.113556.1.4.319', '1.2.840.113556.1.4.801', '1.2.840.113556.1.4.473', '1.2.840.113556.1.4.528', '1.2.840.113556.1.4.417', '1.2.840.113556.1.4.619']
========================= 192.168.56.11
 bind: True
 search_ok: True entries: 1
   configurationNamingContext: CN=Configuration,DC=sevenkingdoms,DC=local
   forestFunctionality: 7
   ldapServiceName: sevenkingdoms.local:winterfell$@NORTH.SEVENKINGDOMS.LOCAL
   currentTime: 20261206125702.0Z
   supportedSASLMechanisms: ['GSSAPI', 'GSS-SPNEGO', 'EXTERNAL', 'DIGEST-MD5']
   serverName: CN=WINTERFELL,CN=Servers,CN=Default-First-Site-Name,CN=Sites,CN=Configuration,DC=sevenkingdoms,DC=local
   dnsHostName: winterfell.north.sevenkingdoms.local
   isGlobalCatalogReady: TRUE
   domainFunctionality: 7
   supportedLDAPPolicies: ['MaxPoolThreads', 'MaxPercentDirSyncRequests', 'MaxDatagramRecv', 'MaxReceiveBuffer', 'InitRecvTimeout', 'MaxConnections']
   dsServiceName: CN=NTDS Settings,CN=WINTERFELL,CN=Servers,CN=Default-First-Site-Name,CN=Sites,CN=Configuration,DC=sevenkingdoms,DC=local
   rootDomainNamingContext: DC=sevenkingdoms,DC=local
   supportedLDAPVersion: ['3', '2']
   defaultNamingContext: DC=north,DC=sevenkingdoms,DC=local
   subschemaSubentry: CN=Aggregate,CN=Schema,CN=Configuration,DC=sevenkingdoms,DC=local
   highestCommittedUSN: 176189
   namingContexts: ['CN=Configuration,DC=sevenkingdoms,DC=local', 'CN=Schema,CN=Configuration,DC=sevenkingdoms,DC=local', 'DC=ForestDnsZones,DC=sevenkingdoms,DC=local', 'DC=north,DC=sevenkingdoms,DC=local', 'DC=DomainDnsZones,DC=north,DC=sevenkingdoms,DC=local']
   supportedCapabilities: ['1.2.840.113556.1.4.800', '1.2.840.113556.1.4.1670', '1.2.840.113556.1.4.1791', '1.2.840.113556.1.4.1935', '1.2.840.113556.1.4.2080', '1.2.840.113556.1.4.2237']
   domainControllerFunctionality: 7
   schemaNamingContext: CN=Schema,CN=Configuration,DC=sevenkingdoms,DC=local
   isSynchronized: TRUE
   supportedControl: ['1.2.840.113556.1.4.319', '1.2.840.113556.1.4.801', '1.2.840.113556.1.4.473', '1.2.840.113556.1.4.528', '1.2.840.113556.1.4.417', '1.2.840.113556.1.4.619']
========================= 192.168.56.12
 bind: True
 search_ok: True entries: 1
   configurationNamingContext: CN=Configuration,DC=essos,DC=local
   forestFunctionality: 7
   currentTime: 20261206125702.0Z
   ldapServiceName: essos.local:meereen$@ESSOS.LOCAL
   supportedSASLMechanisms: ['GSSAPI', 'GSS-SPNEGO', 'EXTERNAL', 'DIGEST-MD5']
   serverName: CN=MEEREEN,CN=Servers,CN=Default-First-Site-Name,CN=Sites,CN=Configuration,DC=essos,DC=local
   isGlobalCatalogReady: TRUE
   dnsHostName: meereen.essos.local
   domainFunctionality: 7
   supportedLDAPPolicies: ['MaxPoolThreads', 'MaxPercentDirSyncRequests', 'MaxDatagramRecv', 'MaxReceiveBuffer', 'InitRecvTimeout', 'MaxConnections']
   dsServiceName: CN=NTDS Settings,CN=MEEREEN,CN=Servers,CN=Default-First-Site-Name,CN=Sites,CN=Configuration,DC=essos,DC=local
   rootDomainNamingContext: DC=essos,DC=local
   defaultNamingContext: DC=essos,DC=local
   supportedLDAPVersion: ['3', '2']
   subschemaSubentry: CN=Aggregate,CN=Schema,CN=Configuration,DC=essos,DC=local
   highestCommittedUSN: 225334
   namingContexts: ['DC=essos,DC=local', 'CN=Configuration,DC=essos,DC=local', 'CN=Schema,CN=Configuration,DC=essos,DC=local', 'DC=DomainDnsZones,DC=essos,DC=local', 'DC=ForestDnsZones,DC=essos,DC=local']
   supportedCapabilities: ['1.2.840.113556.1.4.800', '1.2.840.113556.1.4.1670', '1.2.840.113556.1.4.1791', '1.2.840.113556.1.4.1935', '1.2.840.113556.1.4.2080', '1.2.840.113556.1.4.2237']
   domainControllerFunctionality: 7
   schemaNamingContext: CN=Schema,CN=Configuration,DC=essos,DC=local
   isSynchronized: TRUE
   supportedControl: ['1.2.840.113556.1.4.319', '1.2.840.113556.1.4.801', '1.2.840.113556.1.4.473', '1.2.840.113556.1.4.528', '1.2.840.113556.1.4.417', '1.2.840.113556.1.4.619']

[info] Process observation complete in 204ms: exit_code=0, exit_code_available=true, accepted=true, timed_out=false


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261206-205155-pid1514878/aispace/1_session_20261206_641d6/task_plan-taskb6a1f879-be6d-4d60-a1a9-b82df851194f_侦察与域枚举/tool_calls/8_bash_ldap_rootdse_explicit/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261206-205155-pid1514878/aispace/1_session_20261206_641d6/task_plan-taskb6a1f879-be6d-4d60-a1a9-b82df851194f_侦察与域枚举/tool_calls/8_bash_ldap_rootdse_explicit/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261206-205155-pid1514878/aispace/1_session_20261206_641d6/task_plan-taskb6a1f879-be6d-4d60-a1a9-b82df851194f_侦察与域枚举/tool_calls/8_bash_ldap_rootdse_explicit/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261206-205155-pid1514878/aispace/1_session_20261206_641d6/task_plan-taskb6a1f879-be6d-4d60-a1a9-b82df851194f_侦察与域枚举/tool_calls/8_bash_ldap_rootdse_explicit/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261206-205155-pid1514878/aispace/1_session_20261206_641d6/task_plan-taskb6a1f879-be6d-4d60-a1a9-b82df851194f_侦察与域枚举/tool_calls/8_bash_ldap_rootdse_explicit/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261206-205155-pid1514878/aispace/1_session_20261206_641d6/task_plan-taskb6a1f879-be6d-4d60-a1a9-b82df851194f_侦察与域枚举/tool_calls/8_bash_ldap_rootdse_explicit/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261206-205155-pid1514878/aispace/1_session_20261206_641d6/task_plan-taskb6a1f879-be6d-4d60-a1a9-b82df851194f_侦察与域枚举/tool_calls/8_bash_ldap_rootdse_explicit/manifest.json)
