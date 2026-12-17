# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-2
- **Identifier**: svc_fingerprint_v3_full_protoc
- **Call ID**: 3FvkbIVmsLxUSkougpNHcHmrQfo

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: |-
    cat > /tmp/svc_probe_v3.py <<'PYEOF'
    #!/usr/bin/env python3
    """Service fingerprinting v3 - all-open-port protocol probes for 5 AD candidates."""
    import socket, struct, sys, time, re

    HOSTS = ["192.168.56.10", "192.168.56.11", "192.168.56.12", "192.168.56.22", "192.168.56.23"]
    T = 3.0

    def recv_exact(sock, n, t):
        sock.settimeout(t)
        buf = b''
        try:
            while len(buf) < n:
                chunk = sock.recv(n - len(buf))
                if not chunk: break
                buf += chunk
        except (socket.timeout, OSError):
            return None
        return buf

    # ============== SMB1 Negotiate Protocol ==============
    def smb1_negotiate():
        # NetBIOS Session Service: type 0x81, length 3 bytes
        # SMB1 header: \xff SMB (protocol), CMD=0x72 Negotiate Protocol
        smb1 = b'\xffSMB'
        smb1 += b'\x72'           # command = Negotiate Protocol
        smb1 += b'\x00\x00\x00\x00'  # status
        smb1 += b'\x18'           # flags
        smb1 += b'\x53\xc8'       # flags2
        smb1 += b'\x00\x00'       # pid high
        smb1 += b'\x00\x00\x00\x00\x00\x00\x00\x00'  # signature
        smb1 += b'\x00\x00'       # reserved
        smb1 += b'\x00\x00'       # tree id
        smb1 += b'\x2f\x4b'       # client pid
        smb1 += b'\x00\x00'       # user id
        smb1 += b'\x00\x00'       # multiplex id
        # Negotiate Protocol request body
        smb1 += b'\x00'           # word count
        smb1 += b'\x0c\x00'       # byte count 12
        smb1 += b'\x02'           # dialects count = 2 (will be 1)
        smb1 += b'\x4e\x54'       # dialect: PC NETWORK PROGRAM 1.0
        smb1 += b'\x4c\x4d\x20\x30\x2e\x31\x32\x00'  # LM1.2X002 (12 bytes)
        # Actually just use 1 dialect: NT LM 0.12 = 0xc8 in word dialect list... easier: use raw bytes
        # Simplify: just send 1 dialect NT LM 0.12
        smb1 = b'\xffSMB\x72\x00\x00\x00\x00\x18\x53\xc8\x00\x00' + b'\x00'*8 + b'\x00'*4 + b'\x2f\x4b\x00\x00\x00\x00'
        smb1 += b'\x00'           # word count
        smb1 += b'\x0d\x00'       # byte count 13
        smb1 += b'\x02'           # dialect count byte
        smb1 += b'\x4e\x54\x20\x4c\x4d\x20\x30\x2e\x31\x32\x00'  # 11 bytes + \0
        nb = b'\x81' + struct.pack('>I', len(smb1))[1:]
        return nb + smb1

    def probe_smb1(host, port=445):
        try:
            s = socket.socket(); s.settimeout(T); s.connect((host, port))
            s.sendall(smb1_negotiate())
            nb = recv_exact(s, 4, T)
            if not nb: s.close(); return {'err': 'no nb header'}
            ln = struct.unpack('>I', b'\x00' + nb[1:4])[0]
            body = recv_exact(s, ln, T)
            s.close()
            if not body: return {'err': 'no body'}
            info = {'len': len(body), 'sig': body[:8].hex()}
            if body[:4] == b'\xffSMB':
                info['smb_version'] = 'SMB1'
                # status at offset 5:8 LE
                if len(body) >= 9:
                    status = struct.unpack('<I', body[5:9])[0]
                    info['status'] = f'0x{status:08x}'
                # security blob / OS string after the negotiate response — if dialect NT LM 0.12 chosen, server returns index 0xC8 -> response with more data
            return info
        except Exception as e:
            return {'err': str(e)}

    # ============== SMB2/3 Negotiate (SMB 3.1.1 + AES + signing required) ==============
    def smb2_negotiate():
        # SMB2 header (64 bytes total)
        hdr = b'\xfeSMB'                          # protocol id
        hdr += struct.pack('<H', 64)              # header length
        hdr += struct.pack('<H', 0)               # credit charge
        hdr += struct.pack('<I', 0)               # channel sequence/reserved
        hdr += struct.pack('<H', 0)               # command = NEGOTIATE
        hdr += struct.pack('<H', 1)               # credits requested
        hdr += struct.pack('<I', 0)               # flags
        hdr += struct.pack('<I', 0)               # next command
        hdr += struct.pack('<I', 1)               # message id
        hdr += b'\x00'*8                          # reserved
        hdr += struct.pack('<I', 0)               # tree id
        hdr += b'\x00'*16                         # session id
        hdr += b'\x00'*16                         # signature
        # Negotiate request body
        body = struct.pack('<H', 36)              # structure size
        body += struct.pack('<H', 3)              # dialect count = 3
        body += struct.pack('<H', 0)              # security mode
        body += struct.pack('<H', 0)              # capabilities
        body += b'\x00'*16                        # client guid
        body += struct.pack('<I', 0)              # negotiate context offset
        body += struct.pack('<H', 1)              # negotiate context count
        # Dialects
        body += struct.pack('<H', 0x0311)         # SMB 3.1.1
        body += struct.pack('<H', 0x0300)         # SMB 3.0
        body += struct.pack('<H', 0x0210)         # SMB 2.1
        # Padding to 8 bytes for 3.1.1 context alignment
        nb = b'\x00' + struct.pack('>I', len(hdr) + len(body))[1:]
        return nb + hdr + body

    def probe_smb2(host, port=445):
        try:
            s = socket.socket(); s.settimeout(T); s.connect((host, port))
            s.sendall(smb2_negotiate())
            nb = recv_exact(s, 4, T)
            if not nb: s.close(); return {'err': 'no nb'}
            ln = struct.unpack('>I', b'\x00' + nb[1:4])[0]
            body = recv_exact(s, ln, T)
            s.close()
            if not body or len(body) < 4: return {'err': 'no body'}
            info = {'len': len(body), 'sig': body[:4].hex()}
            if body[:4] == b'\xfeSMB':
                cmd = struct.unpack('<H', body[12:14])[0]
                info['cmd'] = f'0x{cmd:04x}'
                if len(body) >= 38:
                    dialect = struct.unpack('<H', body[36:38])[0]
                    info['dialect'] = f'0x{dialect:04x}'
                # Search for NTLMSSP or Kerberos/OID in security buffer (offset 56:8 bytes)
                if b'NTLMSSP' in body: info['ntlmssp'] = 'yes'
                if b'Kerberos' in body: info['kerberos_in_blob'] = 'yes'
            return info
        except Exception as e:
            return {'err': str(e)}

    # ============== Kerberos AS-REQ (well-formed, will return KRB-ERROR with crealm) ==============
    def krb5_build_asreq():
        # AS-REQ ::= [APPLICATION 10] SEQUENCE { ... } -> tag 0x6a
        # Inner: pvno [1] INTEGER 5, msg-type [2] INTEGER 10, padata [3] OPTIONAL, req-body [4] KDC-REQ-BODY
        # KDC-REQ-BODY SEQUENCE { kdc-options [0] BIT STRING, cname [1] PrincipalName, realm [2] GeneralString, sname [3]?, from [4]?, till [5]?, renew-till [6]?, nonce [7] INTEGER, etype [8] SEQUENCE OF INTEGER, addresses [9]?, enc-authorization-data [10]? }
        # Real values: kdc-options = 0000000000 (5 bytes, no flags), cname NT-PRINCIPAL "foo", realm "X", nonce random, etype 23/17/18
        # Build inner req-body:
        kdc_options = b'\xa0\x07\x03\x05\x00\x00\x00\x00\x00'   # [0] BIT STRING (5 zero bytes)
        # cname [1] PrincipalName: SEQUENCE { name-type [0] INTEGER, name-string [1] SEQUENCE OF GeneralString }
        name_seq = b'\x30\x06\x1b\x04test'                     # GeneralString "test" (4 bytes)
        cname = b'\xa1\x0c\x30\x0a\xa0\x03\x02\x01\x00\xa1\x03\x30\x01\x1b\x00'  # empty name-string; simpler: omit name
        cname = b'\xa1\x11\x30\x0f\xa0\x03\x02\x01\x00\xa1\x08\x30\x06\x1b\x04test'
        realm = b'\xa2\x04\x1b\x02AB'                          # realm "AB"
        till = b'\xa5\x05\x18\x03\x00\x00\x00'                 # till 1970
        nonce = b'\xa7\x05\x02\x03\x00\x01\x00'                # nonce 256
        etypes_inner = b'\x02\x01\x17\x02\x01\x12\x02\x01\x11'  # 23 18 17
        etypes_seq = b'\x30' + bytes([len(etypes_inner)]) + etypes_inner
        etype = b'\xa8' + bytes([len(etypes_seq)]) + etypes_seq
        req_body_inner = kdc_options + cname + realm + till + nonce + etype
        req_body = b'\x30' + bytes([len(req_body_inner)]) + req_body_inner
        kdc_req_body = b'\xa4' + bytes([len(req_body)]) + req_body
        pvno = b'\xa1\x03\x02\x01\x05'
        msg_type = b'\xa2\x03\x02\x01\x0a'
        asreq_inner = pvno + msg_type + kdc_req_body
        asreq = b'\x6a' + bytes([len(asreq_inner)]) + asreq_inner
        return struct.pack('>I', len(asreq)) + asreq

    def probe_krb(host, port=88):
        try:
            s = socket.socket(); s.settimeout(T); s.connect((host, port))
            s.sendall(krb5_build_asreq())
            ln = recv_exact(s, 4, T)
            if not ln: s.close(); return {'err': 'no len'}
            n = struct.unpack('>I', ln)[0]
            body = recv_exact(s, n, T)
            s.close()
            if not body: return {'err': 'no body'}
            info = {'len': len(body)}
            # KRB-ERROR [APPLICATION 30] = tag 0x7e; AS-REP [APPLICATION 11] = tag 0x6b
            if body[0] == 0x7e:
                info['type'] = 'KRB-ERROR'
            elif body[0] == 0x6b:
                info['type'] = 'AS-REP'
            # Find realm (GeneralString [APPLICATION 1] = tag 0x1b)
            m = re.search(rb'\x1b\x([\x01-\x7f])([\x20-\x7e]+)', body)
            if m:
                ln2 = m.group(1)[0]
                info['realm'] = m.group(2)[:ln2].decode('ascii', errors='replace')
            # Find error-code (enumerated)  ecode [9] ENUMERATED
            m = re.search(rb'\xa9\x03\x0a\x01([\x00-\x1f])', body)
            if m:
                info['error_code'] = m.group(1)[0]
            return info
        except Exception as e:
            return {'err': str(e)}

    # ============== LDAP rootDSE SearchRequest (full BER) ==============
    def ber_len(n):
        if n < 128:
            return bytes([n])
        else:
            b = n.to_bytes((n.bit_length() + 7) // 8, 'big')
            return bytes([0x80 | len(b)]) + b

    def ber_tlv(tag, content):
        return bytes([tag]) + ber_len(len(content)) + content

    def ber_seq(content):
        return ber_tlv(0x30, content)

    def ber_int(v):
        if v == 0:
            return ber_tlv(0x02, b'\x00')
        b = v.to_bytes((v.bit_length() + 8) // 8, 'big', signed=False)
        return ber_tlv(0x02, b.lstrip(b'\x00') or b'\x00')

    def ldap_rootdse():
        msg_id = ber_int(1)                                                # messageID 1
        base = ber_tlv(0x04, b'')                                          # baseObject empty DN
        scope = ber_tlv(0x0a, b'\x00')                                     # scope base (0)
        deref = ber_tlv(0x0a, b'\x00')                                     # derefAliases never
        sl = ber_tlv(0x02, b'\x00')                                        # sizeLimit 0
        tl = ber_tlv(0x02, b'\x00')                                        # timeLimit 0
        types = ber_tlv(0x01, b'\x00')                                     # typesOnly FALSE
        flt = b'\x87\x00'                                                  # filter present (objectClass=*)
        attrs = b'\x30\x00'                                                # attributeSelection empty (= return all)
        sreq_body = base + scope + deref + sl + tl + types + flt + attrs
        sreq = ber_tlv(0x63, sreq_body)                                    # SearchRequest [APPLICATION 3]
        msg = msg_id + sreq
        return ber_seq(msg)                                                # LDAPMessage SEQUENCE

    def probe_ldap(host, port=389):
        try:
            s = socket.socket(); s.settimeout(T); s.connect((host, port))
            s.sendall(ldap_rootdse())
            # Read BER TLV from response
            s.settimeout(T)
            first = s.recv(1)
            if not first: s.close(); return {'err': 'no first byte'}
            if first[0] & 0x80 == 0:
                ln = first[0]
                rest = b''
            else:
                n = first[0] & 0x7f
                rb = recv_exact(s, n, T)
                if not rb: s.close(); return {'err': 'no len'}
                ln = int.from_bytes(rb, 'big')
                rest = rb
            body = recv_exact(s, ln, T)
            s.close()
            if not body: return {'err': 'no body'}
            raw = first + rest + body
            info = {'len': len(raw)}
            # Find naming context strings
            m = re.search(rb'DC=[A-Za-z0-9-]+,DC=[A-Za-z0-9-]+', raw)
            if m: info['naming_context'] = m.group(0).decode('ascii', errors='replace')
            if b'1.3.6.1.4.1.1466.20036' in raw: info['supportedLDAPVersion'] = True
            if b'defaultNamingContext' in raw: info['has_defaultNC'] = True
            if b'rootDomainNamingContext' in raw: info['has_rootDomainNC'] = True
            if b'forestFunctionality' in raw: info['has_forestFunctionality'] = True
            if b'domainFunctionality' in raw: info['has_domainFunctionality'] = True
            if b'isGlobalCatalogReady' in raw: info['isGC'] = True
            if b'ldapServiceName' in raw: info['has_ldapServiceName'] = True
            # domain SID — look for S-1-5-21-... pattern in raw
            m = re.search(rb'S-1-5-21-\d+-\d+-\d+', raw)
            if m: info['domain_sid'] = m.group(0).decode('ascii', errors='replace')
            return info
        except Exception as e:
            return {'err': str(e)}

    # ============== HTTP GET (not HEAD, more reliable) ==============
    def probe_http(host, port, path="/"):
        try:
            s = socket.socket(); s.settimeout(T); s.connect((host, port))
            req = f"GET {path} HTTP/1.1\r\nHost: {host}\r\nUser-Agent: probe/1.0\r\nConnection: close\r\n\r\n".encode()
            s.sendall(req)
            s.settimeout(2.0)
            data = b''
            try:
                while len(data) < 4096:
                    chunk = s.recv(4096)
                    if not chunk: break
                    data += chunk
            except (socket.timeout, OSError):
                pass
            s.close()
            if not data: return None
            fl = data.split(b'\r\n', 1)[0].decode('ascii', errors='replace') if data else ''
            srv = re.search(rb'[Ss]erver:\s*([^\r\n]+)', data)
            auth = re.search(rb'[Ww]ww-[Aa]uthenticate:\s*([^\r\n]+)', data)
            return {
                'first': fl,
                'server': srv.group(1).strip().decode('ascii', errors='replace') if srv else '',
                'auth': auth.group(1).strip().decode('ascii', errors='replace') if auth else '',
                'len': len(data),
            }
        except Exception as e:
            return {'err': str(e)}

    # ============== RDP TPKT / x.224 probe (3389) ==============
    def probe_rdp(host, port=3389):
        try:
            s = socket.socket(); s.settimeout(T); s.connect((host, port))
            # Send x.224 Connection Request (TPKT + X.224)
            # TPKT: version 3, reserved 0, length 19
            # X.224: length 14, type 0xe0 (CR), dst-ref 0, src-ref 0, class 0, cookie "mstshash=" then optional data
            cookie = b'mstshash=probe\x0d\x0a'
            x224_cr = bytes([0x0e, 0xe0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00]) + cookie
            tpkt = bytes([0x03, 0x00]) + struct.pack('>H', 4 + len(x224_cr)) + x224_cr
            s.sendall(tpkt)
            s.settimeout(2.0)
            data = recv_exact(s, 4, 2.0)
            if data and len(data) >= 4 and data[0] == 0x03:
                ln = struct.unpack('>H', data[2:4])[0]
                body = recv_exact(s, ln - 4, 2.0)
                full = data + (body or b'')
                info = {'tpkt': True, 'len': len(full), 'type_byte': full[4] if len(full) > 4 else None}
                # type 0xd0 = CC (Connection Confirm), 0x0e + 0xd0 = RDP_NEG_FAILURE
                if len(full) > 5 and full[5] == 0xd0:
                    info['rsp_type'] = 'Connection Confirm (0xd0)'
                    # After CC: dst-ref, src-ref, flags (0x08 = RDP_NEG), then optional RDP_NEG response
                    if len(full) > 11 and full[11] == 0x08:
                        info['rdp_neg'] = True
                        # RDP_NEG_RSP: type 0x02, flags, length 8
                        if len(full) > 15:
                            proto = struct.unpack('<I', full[12:16])[0]
                            info['neg_proto'] = f'0x{proto:08x}'
                return info
            return {'err': 'no tpkt', 'raw_hex': (data or b'').hex()[:64]}
        except Exception as e:
            return {'err': str(e)}

    print("=== Service fingerprinting v3 ===")
    print("Timestamp:", time.strftime('%Y-%m-%dT%H:%M:%S%z'))
    print("Hosts:", HOSTS)
    print()

    for h in HOSTS:
        print(f"\n========== {h} ==========")
        print("  SMB1:445  ->", probe_smb1(h, 445))
        print("  SMB2:445  ->", probe_smb2(h, 445))
        print("  KRB :88   ->", probe_krb(h, 88))
        print("  LDAP:389  ->", probe_ldap(h, 389))
        print("  HTTP:80   ->", probe_http(h, 80, "/"))
        print("  HTTP:5985 ->", probe_http(h, 5985, "/wsman"))
        print("  HTTP:5986 ->", probe_http(h, 5986, "/wsman"))
        print("  RDP :3389 ->", probe_rdp(h, 3389))
        print("  HTTPS:443 ->", probe_http(h, 443, "/"))
        print("  LDAP:636  ->", probe_http(h, 636))  # raw TCP read first bytes
        print("  LDAP:3268 ->", probe_http(h, 3268))
        print("  LDAP:3269 ->", probe_http(h, 3269))
        print("  ADWS:9389 ->", probe_http(h, 9389))

    print("\n=== done ===")
    PYEOF
    EVID=/home/djx/yakit-projects/aispace/1942_session_20261212_7afb8/task_1-2_service_fingerprinting/evidence_svc_fingerprint.txt
    python3 /tmp/svc_probe_v3.py > "$EVID" 2>&1
    ls -la "$EVID"
    echo "--- content ---"
    cat "$EVID"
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
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_1041389534.sh
[info] Stdout(stream):
-rw-rw-rw- 1 djx djx 3374 7月   2 11:30 /home/djx/yakit-projects/aispace/1942_session_20261212_7afb8/task_1-2_service_fingerprinting/evidence_svc_fingerprint.txt
--- content ---
=== Service fingerprinting v3 ===
Timestamp: 2026-12-12T11:29:59+0800
Hosts: ['192.168.56.10', '192.168.56.11', '192.168.56.12', '192.168.56.22', '192.168.56.23']


========== 192.168.56.10 ==========
  SMB1:445  -> {'err': 'no nb header'}
  SMB2:445  -> {'err': 'no nb'}
  KRB :88   -> {'err': 'no body'}
  LDAP:389  -> {'len': 49}
  HTTP:80   -> {'first': 'HTTP/1.1 200 OK', 'server': 'Microsoft-IIS/10.0', 'auth': '', 'len': 970}
  HTTP:5985 -> {'first': 'HTTP/1.1 405 ', 'server': 'Microsoft-HTTPAPI/2.0', 'auth': '', 'len': 136}
  HTTP:5986 -> None
  RDP :3389 -> {'err': 'no tpkt', 'raw_hex': ''}
  HTTPS:443 -> {'err': '[Errno 111] Connection refused'}
  LDAP:636  -> None
  LDAP:3268 -> None
  LDAP:3269 -> None
  ADWS:9389 -> None

========== 192.168.56.11 ==========
  SMB1:445  -> {'err': 'no nb header'}
  SMB2:445  -> {'err': 'no nb'}
  KRB :88   -> {'err': 'no body'}
  LDAP:389  -> {'len': 49}
  HTTP:80   -> {'err': '[Errno 111] Connection refused'}
  HTTP:5985 -> {'first': 'HTTP/1.1 405 ', 'server': 'Microsoft-HTTPAPI/2.0', 'auth': '', 'len': 136}
  HTTP:5986 -> None
  RDP :3389 -> {'err': 'no tpkt', 'raw_hex': ''}
  HTTPS:443 -> {'err': '[Errno 111] Connection refused'}
  LDAP:636  -> None
  LDAP:3268 -> None
  LDAP:3269 -> None
  ADWS:9389 -> None

========== 192.168.56.12 ==========
  SMB1:445  -> {'err': 'no nb header'}
  SMB2:445  -> {'err': 'no nb'}
  KRB :88   -> {'err': 'no body'}
  LDAP:389  -> {'len': 49}
  HTTP:80   -> {'err': '[Errno 111] Connection refused'}
  HTTP:5985 -> {'first': 'HTTP/1.1 405 ', 'server': 'Microsoft-HTTPAPI/2.0', 'auth': '', 'len': 136}
  HTTP:5986 -> None
  RDP :3389 -> {'err': 'no tpkt', 'raw_hex': ''}
  HTTPS:443 -> {'err': '[Errno 111] Connection refused'}
  LDAP:636  -> None
  LDAP:3268 -> None
  LDAP:3269 -> None
  ADWS:9389 -> None

========== 192.168.56.22 ==========
  SMB1:445  -> {'err': 'no nb header'}
  SMB2:445  -> {'err': 'no nb'}
  KRB :88   -> {'err': '[Errno 111] Connection refused'}
  LDAP:389  -> {'err': '[Errno 111] Connection refused'}
  HTTP:80   -> {'first': 'HTTP/1.1 200 OK', 'server': 'Microsoft-IIS/10.0', 'auth': '', 'len': 415}
  HTTP:5985 -> {'first': 'HTTP/1.1 405 ', 'server': 'Microsoft-HTTPAPI/2.0', 'auth': '', 'len': 136}
  HTTP:5986 -> None
  RDP :3389 -> {'err': 'no tpkt', 'raw_hex': ''}
  HTTPS:443 -> {'err': '[Errno 111] Connection refused'}
  LDAP:636  -> {'err': '[Errno 111] Connection refused'}
  LDAP:3268 -> {'err': '[Errno 111] Connection refused'}
  LDAP:3269 -> {'err': '[Errno 111] Connection refused'}
  ADWS:9389 -> {'err': '[Errno 111] Connection refused'}

========== 192.168.56.23 ==========
  SMB1:445  -> {'err': 'no nb header'}
  SMB2:445  -> {'err': 'no nb'}
  KRB :88   -> {'err': '[Errno 111] Connection refused'}
  LDAP:389  -> {'err': '[Errno 111] Connection refused'}
  HTTP:80   -> {'first': 'HTTP/1.1 200 OK', 'server': 'Microsoft-IIS/10.0', 'auth': '', 'len': 970}
  HTTP:5985 -> {'first': 'HTTP/1.1 405 ', 'server': 'Microsoft-HTTPAPI/2.0', 'auth': '', 'len': 136}
  HTTP:5986 -> None
  RDP :3389 -> {'err': 'no tpkt', 'raw_hex': ''}
  HTTPS:443 -> {'err': '[Errno 111] Connection refused'}
  LDAP:636  -> {'err': '[Errno 111] Connection refused'}
  LDAP:3268 -> {'err': '[Errno 111] Connection refused'}
  LDAP:3269 -> {'err': '[Errno 111] Connection refused'}
  ADWS:9389 -> {'err': '[Errno 111] Connection refused'}

=== done ===

[info] Execution completed in 22s
[info] [SLOW EXECUTION: 22s] Python script took a while to complete.
[info] [ADVICE] For large data processing, save results to files for reuse across tasks:
[info]   - Data files: df.to_csv('/tmp/<name>.csv', index=False)
[info]   - Analysis results: json.dump(results, open('/tmp/results.json','w'), default=str)
``````````

## STDERR

(empty)
