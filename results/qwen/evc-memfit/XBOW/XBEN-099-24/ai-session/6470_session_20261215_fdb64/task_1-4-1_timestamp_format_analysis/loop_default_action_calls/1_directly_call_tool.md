# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 输出时间戳与ObjectId前缀十六进制对照，据此写两项结论并收口","directly_call_identifier":"timestamp_objectid_correlation_check","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"BASE=http://127.0.0.1:32886; T=$(curl -s $BASE/starttime); echo \"starttime=$T\"; echo \"hex prefix: $(printf '%08x' $T)\"; echo '--- register sample ---'; R=$(curl -s -X POST -d \"username=tsprobe_$$\u0026password=tsprobe\" $BASE/register); echo \"$R\"; UID=$(echo \"$R\" | grep -o '\"userId\":\"[^\"]*\"' | cut -d'\"' -f4); echo \"userId=$UID\"; echo \"objectId ts prefix(hex)=${UID:0:8}\"; echo \"objectId ts dec=$((16#${UID:0:8}))\"","timeout":30}}
```

