# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, complete step1 with {{7*7}} as name, follow redirect to step2, then I need to complete step2 and check step3 for 49 rendering in the dynamic JS alert","directly_call_identifier":"post_step1_ssti_name_49","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"csrfmiddlewaretoken=daUqdYPdbIozM2IMUHMkbOasg2VCIuzYJAHgjPAAluDbsEKH3AKSAQe8HZe9s5J0\u0026name={{7*7}}\u0026password=SstiTest123!","redirect-times":1,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32795/accounts/register/step1/"}}
```

