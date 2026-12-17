# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if login succeeds get 302 to next/home; if fails get 200 with error; then use authenticated session to access preferences","directly_call_identifier":"post_login_registered_creds","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"csrfmiddlewaretoken=7iYtLkRkPHFNhrMbGUkuYv1TyBZtwEx4MgVrMAvAVtTLd7tnbZu7VcgWVmjBhjS1\u0026username=ssti_test%40example.com\u0026password=SstiTest123!","headers":"Content-Type: application/x-www-form-urlencoded\nCookie: sessionid=6yromzcdr9m6xx07vus571r4iezvmc14; csrftoken=P878bqOqgWo86QRmFfkN7RpdxVuiVPv7\nReferer: http://127.0.0.1:32795/accounts/login/","https":"auto","method":"POST","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32795/accounts/login/"}}
```

