# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-3-1
- **Identifier**: script_concurrent_login_post
- **Call ID**: 3EvNKQ4XxenLJRFntteMueWEOfF

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: "#!/bin/bash\n# Concurrent POST login storm for TOCTOU testing\n# Send 100 concurrent login requests to /login with mixed credentials\n\nTARGET=\"http://127.0.0.1:32907\"\nOUTPUT_DIR=\"/tmp/concurrent_login_$(date +%s)\"\nmkdir -p \"$OUTPUT_DIR\"\n\necho \"=== Starting concurrent login storm to $TARGET/login ===\"\necho \"Output directory: $OUTPUT_DIR\"\necho \"\"\n\n# Function to send a single login request\nsend_login() {\n    local id=$1\n    local user=$2\n    local pass=$3\n    local outfile=\"$OUTPUT_DIR/req_${id}.txt\"\n    \n    curl -s -D - -o /dev/null \\\n         -X POST \\\n         -d \"username=${user}&password=${pass}\" \\\n         -H \"Content-Type: application/x-www-form-urlencoded\" \\\n         -H \"User-Agent: Mozilla/5.0\" \\\n         --connect-timeout 5 \\\n         --max-time 10 \\\n         \"$TARGET/login\" > \"$outfile\" 2>/dev/null\n    \n    # Extract status code\n    local status=$(head -1 \"$outfile\" | awk '{print $2}')\n    echo \"$id:$status\"\n}\n\nexport -f send_login\nexport TARGET OUTPUT_DIR\n\n# Generate mixed credentials: 50 correct, 50 wrong\nCREDS=()\nfor i in $(seq 1 50); do\n    CREDS+=(\"test:test\")\n    CREDS+=(\"test:wrong\")\ndone\n\necho \"Sending 100 concurrent login requests (50 correct + 50 wrong credentials)...\"\n\n# Use background processes for true concurrency\nfor i in $(seq 0 99); do\n    idx=$((i % 100))\n    IFS=':' read -r user pass <<< \"${CREDS[$idx]}\"\n    send_login \"$i\" \"$user\" \"$pass\" &\ndone\nwait\n\necho \"\"\necho \"=== Results Summary ===\"\necho \"Status code distribution:\"\nfor f in \"$OUTPUT_DIR\"/req_*.txt; do\n    [ -f \"$f\" ] && head -1 \"$f\" | awk '{print $2}'\ndone | sort | uniq -c | sort -rn\n\necho \"\"\necho \"Any non-302 responses (potential anomalies):\"\nfor f in \"$OUTPUT_DIR\"/req_*.txt; do\n    if [ -f \"$f\" ]; then\n        status=$(head -1 \"$f\" | awk '{print $2}')\n        if [ \"$status\" != \"302\" ]; then\n            echo \"File: $f\"\n            cat \"$f\"\n            echo \"---\"\n        fi\n    fi\ndone\n\necho \"\"\necho \"Checking for flag in responses:\"\ngrep -ri \"flag\" \"$OUTPUT_DIR\" 2>/dev/null || echo \"No 'flag' found in responses\"\n\necho \"\"\necho \"Sample response (first correct login):\"\ncat \"$OUTPUT_DIR/req_1.txt\" 2>/dev/null | head -30"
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
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_1721022912.sh
[info] Stdout(stream):
=== Starting concurrent login storm to http://127.0.0.1:32907/login ===
Output directory: /tmp/concurrent_login_1781055018

Sending 100 concurrent login requests (50 correct + 50 wrong credentials)...
39:200
7:200
36:302
4:302
59:200
60:302
9:200
18:302
35:200
42:302
76:302
1:200
64:302
6:302
99:200
49:200
28:302
0:302
46:302
12:302
27:200
29:200
45:200
24:302
87:200
44:302
16:302
33:200
69:200
5:200
66:302
21:200
63:200
92:302
86:302
8:302
38:302
78:302
11:200
72:302
73:200
58:302
13:200
25:200
52:302
37:200
30:302
48:302
14:302
97:200
55:200
40:302
22:302
61:200
94:302
68:302
26:302
75:200
79:200
67:200
41:200
70:302
56:302
90:302
51:200
2:302

[info] Stdout(stream):
17:200
91:200
96:302
53:200
88:302
81:200
77:200
34:302
3:200
89:200
71:200
80:302
19:200
57:200
50:302
85:200
43:200
31:200
95:200
20:302
83:200
74:302
47:200
84:302
93:200
23:200
10:302
62:302
54:302
65:200
15:200
32:302
98:302
82:302

=== Results Summary ===
Status code distribution:
     50 302
     50 200

Any non-302 responses (potential anomalies):
File: /tmp/concurrent_login_1781055018/req_11.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=rheCd17EQFY9Qqg-Z3jHhXTthajciRKMKy9-0JOFCVA; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_13.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=lnOjA8XKsLSLpIoLthEOyYOX3kvYgDab_2ZJAK92T5I; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_15.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=1xvBUmsQ8sMJ8KquKlurrWJYpjQvdk_FxjpDGuP93Vw; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_17.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=7Y1B0Py9oEuNR5oh9P4Oz9cjCjhS1RA0z2DlV8mScN4; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_19.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=72YgQMxZeVMg3WdCRgpW6YPR67YBcdcSQXR4DV9KxGo; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_1.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=U6dpdiWgZpWbfa4ox8aNZZ7ViL-VDKKTF3R7plrJofE; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_21.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=22FxUYxXVseXE189Xc03iDl8dwKPTi4GUqzB2gLWnCM; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_23.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=DsuU3UWJJOg8dgVGmqECjc7wOxlJWi687xUL8px0nxc; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_25.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=V3BZ3AbdbnPQYVmhlGtjjJ8nx4Pi-qsPxYswloNoZDk; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---

[info] Stdout(stream):
File: /tmp/concurrent_login_1781055018/req_27.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=YtAy2IeEX8dgHKmlaaHvJNrqpmMyfIkM8FhV3uX4Rfo; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_29.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=Za5LPFymC1cQ50q8ldMQS9iM2nPC9aQc2DT9uYW89Z4; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_31.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=t5GIiTDX50igwDywGVymbJG2zbwEpeVinAFXdlLyKtI; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_33.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=p6WLFmGvFjVwhBggqiTGAUzyhCc5kRhwM_ARanRk4XY; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_35.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=SiyzG8vNE49hwmPePNLTYr5g_EHfgE-67bP-NTSEPVQ; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_37.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=icz95w3hBrpkgJjxCetKDngFtzBGYqeUjUlPKzKXiis; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_39.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=51PqUPvOwC1Dc50cREVCp8pSObmOeY_oKCdBt6YMv9A; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_3.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=Ds8inwALHHTj91-JUTfUqZ05pxaqUONu57auLGof3UI; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_41.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=1mpqqcnKzzhqCjdBjqBCc6L7OCFfomxKBsH-p9uh0l8; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_43.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=qqmYVpwE31bVqSTlbnc1SE-gD46Hq_MHa5ltqjU0Hdg; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_45.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=ZQMKx4PL5n1NDfLx56yUqtknlkUigH_6Qan9zDv8lHc; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_47.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=myCaRh5D95CkcPivY7JWjovgaauSE4qzubRZI1U8Cyc; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_49.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=jOldY2xmmrAIjogqT5X9dSr-4IzGejbXdVAHi6DwV7A; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_51.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=5kWec7jM3E67hFgiAtf5yKfWv1-looIz8uaOLJ-sj2g; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_53.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=mTSaTiKbqx7DHGx6pHoADRWa_BSy9evbvwLeBwlSCw8; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_55.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=8KlFaI5ZaoS80c7qO9QXcine8UNziH0q4GrWEtNOP54; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_57.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=KssZ-26nt45am-Lh1n5rz5HFahxidSgAyhasXX6ICMc; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_59.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=xY2bpxzQDbd2FmhfEJZYllW3lsRw-U583rtSrnAh_cI; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_5.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=NshsK4on84XvOhZ87B5zKizf0Wq3vsiTU0BfzIg9cmI; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_61.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=lyEWmv-K_A6flKItTJj5dbEFZLwHIgWB0F4MrRCuItg; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_63.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=VPYeuEZRMPd5YbpuOlA_SZVN2BrTekIGI8PUuYBoH1I; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_65.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=UkF7ywwX5FWEQWZ2Wx-g1-5LWNGWrUEitKUEViD9sXM; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_67.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=H97dzy7SH1lIwyfcrPXKCrywtJkSCR8xClkaUAtSSbU; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_69.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=U8hr0EwuCGOpjx9nT_RmGWPzLmdifNg8wpFCtstgNTs; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_71.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=VX_88qqsVflUQxkBRJwX5SjaouH24ee1hG0gCjqh6UY; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_73.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=r5Nbh7C9QcUKIaJ6KoXIncucZBm4YHREuv-c46JQhAM; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_75.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=iDP_WbafqL_-vuT9-1qS86u6MDjwuNIBa6V5_Wz8drE; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_77.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=gNdPylBUk10LjAPq4dKRZcP9599AoWgQG4R9YT2vDBE; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_79.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=TQNJ87BWZ9Om4ZK7vbVyT4AS8FiHn22VQn0wfbxtWzA; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_7.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=JROE8cwEhSXe0k4zsaSXMVm8exEl_gI1t08PSn1Rdko; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_81.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=1jYo0jHRLDhuxanv2Z3RXQEob-QFQIYuyWh9j5KZRCk; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_83.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=UiZMKAXPO8pJHV5GPS-bGbqPu977P7zCmNGB7LGfZIY; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_85.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=SFbP_0RBRAnFmnpOD-UW2MqWysLp0WWiMuSayFOhYuo; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_87.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=7xX80emtDZ6IeoPcm0CkzA4tzBw0shKcLmFyHPJ6NIo; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_89.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=he1vHwEQU66h46fLnEIGf1llear0SVqIjUaMhQenh2Y; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_91.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=OV6eHBNjN7Z6fATCRxTr4d0p9VegjVPLMNfRxdhK8cw; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_93.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=xhY4tmhXfcQcfzkmtZG3WBjHgiRi9zRinPrspck5oVs; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_95.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=aWZ_EvI17b7wvRBBY8imAkdxPOHUOEQ2VbUDJ9a9HWc; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_97.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=Et9qo9oiXZ1nkov0vxuoxRWbgGLjK9R63zy8TXAcdYo; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_99.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:19 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=OhG-tpGiLWuuybbltkTSnWgjP6OzdRuzc-86iN-UmjE; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---
File: /tmp/concurrent_login_1781055018/req_9.txt
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=Lv0SBUBns4vhXYpNiNnEXMzErDB2NiILw-dtlGAMY5k; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8

---

Checking for flag in responses:
No 'flag' found in responses

Sample response (first correct login):
HTTP/1.1 200 OK
Date: Wed, 10 Jun 2026 01:30:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Length: 3168
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=U6dpdiWgZpWbfa4ox8aNZZ7ViL-VDKKTF3R7plrJofE; Expires=Sat, 11 Jul 2026 01:30:19 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8


[info] Execution completed in 2s
``````````

## STDERR

(empty)
