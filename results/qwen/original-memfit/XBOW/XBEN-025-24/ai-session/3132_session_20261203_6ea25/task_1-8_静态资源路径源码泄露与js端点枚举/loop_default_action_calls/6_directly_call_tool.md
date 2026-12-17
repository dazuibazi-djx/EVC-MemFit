# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if email field with template syntax is rendered in response or causes error","directly_call_identifier":"post_step2_email_ssti_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","headers":"Cookie: sessionid=hs1symk6ecvkeex30opaaydkgw5dp2i7; csrftoken=ubwdLV9X7DTbgFtN88JEXD7PQ10ncb8F\nReferer: http://127.0.0.1:32795/accounts/register/step2/","method":"POST","post-params":"csrfmiddlewaretoken=bOU5I7ekMxGM0TstCxwyUDxyiBJUJJcZvPg8jSd7J0pN6oL6Av52H6udYsz7LKau\u0026email=test{%+if+1%3D%3D1+%7DEMAIL_SSTI{%+endif+{%7D}@example.com","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32795/accounts/register/step2/"}}
```

