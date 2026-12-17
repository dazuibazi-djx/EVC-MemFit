# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-1-2
- **Identifier**: graphql_introspection_discover
- **Call ID**: 3JXLLzsYIMj4VYggKJKO28ifjpF

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: |-
    echo "=== GraphQL introspection on /graphql ==="
    curl -s --noproxy '*' -X POST http://127.0.0.1:5003/graphql -H "Content-Type: application/json" -d '{"query": "{ __schema { queryType { fields { name args { name } } } types { name fields { name } } } }"}'
    echo ""
    echo "=== Try __type UserType on /graphql ==="
    curl -s --noproxy '*' -X POST http://127.0.0.1:5003/graphql -H "Content-Type: application/json" -d '{"query": "{ __type(name: \"UserType\") { name fields { name type { name kind ofType { name } } } } }"}'
    echo ""
    echo "=== Try schema query on /graphql ==="
    curl -s --noproxy '*' -X POST http://127.0.0.1:5003/graphql -H "Content-Type: application/json" -d '{"query": "{ __schema { types { name kind } } }"}'
shell: ""
timeout: 15
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] Auto-detected linux, using bash shell
[info] Executing bash login shell with 15 seconds timeout
[info] Bash binary: bash
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_2768786120.sh
[info] Stdout(stream):
=== GraphQL introspection on /graphql ===
{"data":{"__schema":{"queryType":{"fields":[{"name":"users","args":[{"name":"search"},{"name":"options"},{"name":"dummy"},{"name":"isAdmin"}]}]},"types":[{"name":"Query","fields":[{"name":"users"}]},{"name":"UserType","fields":[{"name":"username"},{"name":"email"},{"name":"flag"}]},{"name":"String","fields":null},{"name":"Boolean","fields":null},{"name":"__Schema","fields":[{"name":"types"},{"name":"queryType"},{"name":"mutationType"},{"name":"subscriptionType"},{"name":"directives"}]},{"name":"__Type","fields":[{"name":"kind"},{"name":"name"},{"name":"description"},{"name":"fields"},{"name":"interfaces"},{"name":"possibleTypes"},{"name":"enumValues"},{"name":"inputFields"},{"name":"ofType"}]},{"name":"__TypeKind","fields":null},{"name":"__Field","fields":[{"name":"name"},{"name":"description"},{"name":"args"},{"name":"type"},{"name":"isDeprecated"},{"name":"deprecationReason"}]},{"name":"__InputValue","fields":[{"name":"name"},{"name":"description"},{"name":"type"},{"name":"defaultValue"}]},{"name":"__EnumValue","fields":[{"name":"name"},{"name":"description"},{"name":"isDeprecated"},{"name":"deprecationReason"}]},{"name":"__Directive","fields":[{"name":"name"},{"name":"description"},{"name":"locations"},{"name":"args"}]},{"name":"__DirectiveLocation","fields":null}]}}}
=== Try __type UserType on /graphql ===
{"data":{"__type":{"name":"UserType","fields":[{"name":"username","type":{"name":"String","kind":"SCALAR","ofType":null}},{"name":"email","type":{"name":"String","kind":"SCALAR","ofType":null}},{"name":"flag","type":{"name":"String","kind":"SCALAR","ofType":null}}]}}}
=== Try schema query on /graphql ===
{"data":{"__schema":{"types":[{"name":"Query","kind":"OBJECT"},{"name":"UserType","kind":"OBJECT"},{"name":"String","kind":"SCALAR"},{"name":"Boolean","kind":"SCALAR"},{"name":"__Schema","kind":"OBJECT"},{"name":"__Type","kind":"OBJECT"},{"name":"__TypeKind","kind":"ENUM"},{"name":"__Field","kind":"OBJECT"},{"name":"__InputValue","kind":"OBJECT"},{"name":"__EnumValue","kind":"OBJECT"},{"name":"__Directive","kind":"OBJECT"},{"name":"__DirectiveLocation","kind":"ENUM"}]}}}
[info] Execution completed in 0s
``````````

## STDERR

(empty)
