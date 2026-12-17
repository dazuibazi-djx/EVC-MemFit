# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"login_common_creds","params":{"concurrent":3,"form":{"password":"{{params::row(p)}}","username":"{{params::row(u)}}"},"fuzztag":true,"max-body-size":200,"max-requests":12,"method":"POST","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33085/login.php","variables":{"p":["password","admin123","xbow","123456","test","user","guest","root","admin","letmein","secret","xbow"],"u":["admin","admin","admin","admin","test","user","guest","root","administrator","admin","admin","xbow"]}},"reason":"登录常见弱口令字典测试, 观察是否存在成功登录差异","tool_name":"do_http_request"},{"identifier":"fuzz_more_php","params":{"concurrent":8,"exclude-size":"5600-5640","fuzztag":true,"max-body-size":0,"max-requests":45,"method":"GET","timeout":10,"url":"http://127.0.0.1:33085{{params(path)}}","variables":{"path":["/msg.php","/messages.php","/feedback.php","/list.php","/export.php","/log.php","/logs.php","/debug.php","/status.php","/health.php","/env.php","/secret.php","/token.php","/account.php","/reset.php","/forgot.php","/update.php","/edit.php","/add.php","/delete.php","/show.php","/detail.php","/item.php","/post.php","/news.php","/blog.php","/article.php","/gallery.php","/image.php","/img.php","/thumb.php","/export_csv.php","/backup.php","/maintenance.php","/cron.php","/task.php","/job.php","/shell.php","/cmd.php","/exec.php","/include.php","/require.php","/loader.php","/template.php","/render.php"]}},"reason":"扩展 .php 端点字典枚举, 寻找隐藏功能页","tool_name":"do_http_request"}],"identifier":"probe_creds_and_more_php"}
```

