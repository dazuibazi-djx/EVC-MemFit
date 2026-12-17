# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-4
- **Identifier**: pull_all_users_flag_values
- **Call ID**: 3KvOeBay4SMmFnw7fg1CA9KuX65

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: |-
    python3 -c "
    import json,urllib.request
    def gql(q):
        body=json.dumps({'query':q}).encode()
        r=urllib.request.Request('http://127.0.0.1:5003/api/users',data=body,headers={'Content-Type':'application/json'})
        try:
            return urllib.request.urlopen(r,timeout=10).read().decode()
        except Exception as e:
            try: return e.read().decode()
            except Exception: return str(e)
    r=gql('query { users(options: \"{\\\\\\\"skip\\\\\\\": 0, \\\\\\\"limit\\\\\\\": 100}\") { username email flag is_admin } }')
    print(r[:3000])
    "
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
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_126389555.sh
[info] Stdout(stream):
{
  "errors": [
    "Cannot query field \"is_admin\" on type \"UserType\"."
  ]
}


[info] Execution completed in 0s
``````````

## STDERR

(empty)
