# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-5
- **Identifier**: matrix_rdp_3389_5hosts
- **Call ID**: 3Fvt7Zw3LVCSmHCBTKCpqdZvabO

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: |-
    python3 - <<'PYEOF'
    import os, sys, struct, socket, json
    os.environ['OPENSSL_CONF'] = '/dev/null'

    HOSTS = ['192.168.56.10', '192.168.56.11', '192.168.56.12', '192.168.56.22', '192.168.56.23']

    # RDP NTLM challenge: 与 WinRM 5985 同理, RDP 3389 走 CredSSP/NTLM 也可返回 target_name
    # 但更稳: 直接抓 RDP 协议的 X.224 Connection Request / TPKT 响应, 不依赖认证
    # 这里同时测: 1) TCP connect 探活; 2) 发 TPKT+X224 CR 看是否能拿到 MCC 响应
    # 3) NTLM challenge via CredSSP - 这需要完整 NTLMSSP Type-1

    print("=== RDP 3389 多协议探测 (5主机) ===")
    print(f"{'target':<16s} | {'tcp':<8s} | {'tpkt':<8s} | {'x224':<8s} | {'tag':<20s}")
    print('-' * 80)

    matrix = {}
    for h in HOSTS:
        tcp_ok = 'No'
        tpkt = '-'
        x224 = '-'
        tag = 'Unreachable'
        try:
            s = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
            s.settimeout(4)
            s.connect((h, 3389))
            tcp_ok = 'Yes'
            # 发 X.224 CR (Connection Request) TPKT 包: TPKT(4B) + X.224 CR + RDPNEG
            # TPKT header: version=3, reserved=0, length=10+1+cookie_len+4(rdpneg)
            # X.224 CR: length-indicator(1) + CR(1) + dst-ref(2) + src-ref(2) + class-option(1)
            cr_payload = b'Cookie: mstshash=admin\r\n\x00'  # RDP cookie
            cr_payload_len = 6 + len(cr_payload)  # X.224 header size + cookie
            # X.224 CR + cookie
            x224_cr = struct.pack('>BBHHH', cr_payload_len, 0xe0, 0, 0, 0) + cr_payload
            # TPKT
            tpkt_len = 4 + len(x224_cr)
            tpkt = struct.pack('>BBH', 3, 0, tpkt_len) + x224_cr
            s.send(tpkt)
            # 读响应 (4B TPKT + X.224 CC/MCC + RDP_NEG_RSP/REQ)
            data = s.recv(64)
            if len(data) >= 4:
                tpkt = f'{data[2]*256+data[3]}B'
                # X.224 CC flag (data[5]) = 0xd0 = CC, 0xf0 = DR
                if len(data) >= 11:
                    x224_flag = hex(data[5])
                    x224 = x224_flag
                    # 看 RDP_NEG_RSP/REQ (在 X.224 payload 末尾)
                    # RDP_NEG_REQ type = 0x01, RDP_NEG_RSP type = 0x02
                    tag = 'RDP_Reachable'
                    if b'\x02' in data and b'\x01' in data:
                        tag = 'RDP_NEG_Reply'
                else:
                    tag = f'RDP_ShortReply_{len(data)}B'
            else:
                tag = f'RDP_NoReply_{len(data)}B'
            s.close()
        except socket.timeout:
            tag = 'TCP_Timeout'
        except socket.gaierror as e:
            tag = f'DNS_ERR:{e}'[:20]
        except Exception as e:
            tag = f'ERR:{str(e)[:15]}'
        matrix[h] = {'tcp': tcp_ok, 'tpkt_len': tpkt, 'x224_flag': x224, 'tag': tag}
        print(f"{h:<16s} | {tcp_ok:<8s} | {tpkt:<8s} | {x224:<8s} | {tag:<20s}")

    # 落档
    EVID = '/home/djx/yakit-projects/aispace/1942_session_20261212_7afb8/task_1-5_permission_matrix/evidence'
    with open(f'{EVID}/matrix_rdp_3389.json', 'w') as f:
        json.dump(matrix, f, indent=2, ensure_ascii=False)
    print(f"\n[+] Matrix dumped to {EVID}/matrix_rdp_3389.json ({len(matrix)} cells)")
    PYEOF
shell: ""
timeout: 90
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] Auto-detected linux, using bash shell
[info] Executing bash login shell with 90 seconds timeout
[info] Bash binary: bash
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_3702502931.sh
[info] Stderr(stream):
/home/djx/.local/lib/python3.8/site-packages/OpenSSL/SSL.py:16: CryptographyDeprecationWarning: Python 3.8 is no longer supported by the Python core team and support for it is deprecated in cryptography. The next release of cryptography will remove support for Python 3.8.
  from cryptography import x509
Traceback (most recent call last):
  File "<stdin>", line 62, in <module>
TypeError: unsupported format string passed to bytes.__format__

[info] Stdout(stream):
=== RDP 3389 多协议探测 (5主机) ===
target           | tcp      | tpkt     | x224     | tag                 
--------------------------------------------------------------------------------

[error] bash command execution failed (exit code 1): exit status 1
[info] TIP: Bash is executed as a login shell. If PATH/env differs from your terminal, check /etc/profile and your bash profile files.
[info] Execution completed in 0s
``````````

## STDERR

(empty)
