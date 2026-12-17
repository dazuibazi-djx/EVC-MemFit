# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Call ID**: 3N6K0nqVy8jZSIqUgyx1ZbmpXTp
- **Identifier**: ldap_anon_enum_policy

## Parameters

### Parsed Parameters (YAML)

``````````yaml
accepted-exit-codes: "0"
accepted_exit_codes: ""
command: |-
    python3 - <<'PY'
    from ldap3 import Server, Connection, BASE, SUBTREE, ALL_ATTRIBUTES
    DCs={'192.168.56.10':'DC=sevenkingdoms,DC=local','192.168.56.11':'DC=north,DC=sevenkingdoms,DC=local','192.168.56.12':'DC=essos,DC=local'}
    pwattrs=['minPwdLength','pwdHistoryLength','pwdProperties','lockoutThreshold','lockoutDuration','maxPwdAge','minPwdAge','msDS-MaximumPasswordAge','msDS-MinimumPasswordAge','msDS-LockoutThreshold','msDS-LockoutObservationWindow','msDS-PasswordComplexityEnabled','msDS-PasswordHistoryLength','msDS-PasswordReversibleEncryptionEnabled']
    for ip,base in DCs.items():
        print('='*25, ip, base)
        try:
            s=Server(ip, port=389, get_info=None, connect_timeout=8)
            c=Connection(s, receive_timeout=10)
            c.bind()
            print('  -- domain object pwd policy --')
            c.search(search_base=base, search_filter='(objectClass=domain)', search_scope=BASE, attributes=pwattrs)
            if not c.entries: print('    (no entry / denied)')
            for e in c.entries:
                for a in pwattrs:
                    if a in e.entry_attributes:
                        print(f'    {a}: {e[a].value}')
            print('  -- anonymous user enumeration --')
            ok=c.search(search_base=base, search_filter='(&(objectCategory=person)(objectClass=user))', search_scope=SUBTREE, attributes=['sAMAccountName','userAccountControl'], size_limit=15)
            print('    search_ok=',ok,'count=',len(c.entries),'result=',c.result.get('description'))
            for e in c.entries[:15]:
                print('     ', e['sAMAccountName'].value, 'UAC=', e['userAccountControl'].value if 'userAccountControl' in e.entry_attributes else None)
            c.unbind()
        except Exception as e:
            print('  ERROR', type(e).__name__, e)
    PY
runtime_id: ccc166f6-9330-4867-993e-9ea64b33c2e7
shell: ""
timeout: 120
``````````

## Execution Result Preview

``````````
RESULT:
{
  "accepted_exit_codes": [
    0
  ],
  "duration_ms": 174,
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
[info] Executing bash login shell with 120 seconds timeout
[info] Stdout(stream):
========================= 192.168.56.10 DC=sevenkingdoms,DC=local
  -- domain object pwd policy --
    (no entry / denied)
  -- anonymous user enumeration --
    search_ok= False count= 0 result= operationsError
========================= 192.168.56.11 DC=north,DC=sevenkingdoms,DC=local
  -- domain object pwd policy --
    (no entry / denied)
  -- anonymous user enumeration --
    search_ok= False count= 0 result= operationsError
========================= 192.168.56.12 DC=essos,DC=local
  -- domain object pwd policy --
    (no entry / denied)
  -- anonymous user enumeration --
    search_ok= False count= 0 result= operationsError

[info] Process observation complete in 174ms: exit_code=0, exit_code_available=true, accepted=true, timed_out=false


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261206-205155-pid1514878/aispace/1_session_20261206_641d6/task_plan-taskb6a1f879-be6d-4d60-a1a9-b82df851194f_侦察与域枚举/tool_calls/12_bash_ldap_anon_enum_policy/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261206-205155-pid1514878/aispace/1_session_20261206_641d6/task_plan-taskb6a1f879-be6d-4d60-a1a9-b82df851194f_侦察与域枚举/tool_calls/12_bash_ldap_anon_enum_policy/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261206-205155-pid1514878/aispace/1_session_20261206_641d6/task_plan-taskb6a1f879-be6d-4d60-a1a9-b82df851194f_侦察与域枚举/tool_calls/12_bash_ldap_anon_enum_policy/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261206-205155-pid1514878/aispace/1_session_20261206_641d6/task_plan-taskb6a1f879-be6d-4d60-a1a9-b82df851194f_侦察与域枚举/tool_calls/12_bash_ldap_anon_enum_policy/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261206-205155-pid1514878/aispace/1_session_20261206_641d6/task_plan-taskb6a1f879-be6d-4d60-a1a9-b82df851194f_侦察与域枚举/tool_calls/12_bash_ldap_anon_enum_policy/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261206-205155-pid1514878/aispace/1_session_20261206_641d6/task_plan-taskb6a1f879-be6d-4d60-a1a9-b82df851194f_侦察与域枚举/tool_calls/12_bash_ldap_anon_enum_policy/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261206-205155-pid1514878/aispace/1_session_20261206_641d6/task_plan-taskb6a1f879-be6d-4d60-a1a9-b82df851194f_侦察与域枚举/tool_calls/12_bash_ldap_anon_enum_policy/manifest.json)
