#!/usr/bin/env python3
# Erzeugt die KeePass-Testdateien für lib/kdbx.test.js mit pykeepass (nur erfundene Demodaten).
# Aufruf (in einer eigenen Python-Umgebung mit pykeepass 4.2):
#   python -I make.py <ziel-ordner>
# Die Schlüssel-Ableitung ist absichtlich billig (wenig Speicher, wenige Runden), damit die Tests
# schnell laufen; Aufbau und Verfahren sind dieselben wie bei echten Dateien. KDBX 3.1 kann
# pykeepass nicht neu anlegen: diese Datei entsteht in make31.mjs mit kdbxweb aus kdbx4-aes.kdbx.
import hashlib
import os
import sys
from datetime import datetime, timezone

from construct import Container
from pykeepass import create_database

OUT = sys.argv[1] if len(sys.argv) > 1 else '.'

ARGON2D = b'\xefcm\xdf\x8c)DK\x91\xf7\xa9\xa4\x03\xe3\n\x0c'
ARGON2ID = b'\x9e)\x8b\x19V\xdbGs\xb2=\xfc>\xc6\xf0\xa1\xe6'
AESKDF = b'\xc9\xd9\xf3\x9ab\x8aD`\xbft\r\x08\xc1\x8aO\xea'

# Feste Schlüsseldatei im XML-Format 2.0 (32 Byte, Prüfsumme sind die ersten 4 Byte von SHA-256).
KEY = bytes(range(32))


def keyfile_v2(path):
    h = hashlib.sha256(KEY).hexdigest()[:8].upper()
    hexkey = KEY.hex().upper()
    groups = ' '.join(hexkey[i:i + 8] for i in range(0, 64, 8))
    with open(path, 'w', encoding='utf-8') as f:
        f.write('<?xml version="1.0" encoding="utf-8"?>\n<KeyFile>\n\t<Meta>\n\t\t<Version>2.0</Version>\n'
                '\t</Meta>\n\t<Key>\n\t\t<Data Hash="%s">%s</Data>\n\t</Key>\n</KeyFile>\n' % (h, groups))


def item(t, key, value, nxt):
    return Container(type=t, key=key, value=value, next_byte=nxt)


def set_kdf(kp, kind):
    d = kp.kdbx.header.value.dynamic_header.kdf_parameters.data.dict
    salt = d['S'].value
    if kind == 'aes':
        d.clear()
        d['$UUID'] = item(0x42, '$UUID', AESKDF, 0x05)
        d['R'] = item(0x05, 'R', 1000, 0x42)
        d['S'] = item(0x42, 'S', salt, 0x00)
        return
    d['$UUID'].value = ARGON2ID if kind == 'argon2id' else ARGON2D
    d['M'].value = 1024 * 1024
    d['I'].value = 2
    d['P'].value = 2


def fill(kp, full=True):
    root = kp.root_group
    internet = kp.add_group(root, 'Internet')
    shops = kp.add_group(internet, 'Shops')
    kp.add_group(root, 'Leer')

    e = kp.add_entry(internet, 'Demo Mail', 'anna@example.org', 'alt-1', url='https://mail.example.org', notes='Erste Zeile\nZweite Zeile')
    e.save_history()
    e.password = 'alt-2'
    e.save_history()
    e.password = 'Neu!Kennwort-3'
    e.otp = 'otpauth://totp/Demo%20Mail:anna%40example.org?secret=JBSWY3DPEHPK3PXP&period=30&digits=6&issuer=Demo%20Mail'
    e.tags = ['privat', 'wichtig']
    e.set_custom_property('Kundennummer', '4711')
    e.set_custom_property('PIN', '0000', protect=True)
    e.expires = True
    e.expiry_time = datetime(2030, 1, 2, 3, 4, 5, tzinfo=timezone.utc)

    s = kp.add_entry(shops, 'Demo Shop', 'kunde', 'shop-pw', url='https://shop.example.com')
    s.set_custom_property('TimeOtp-Secret-Base32', 'GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ', protect=True)
    s.set_custom_property('TimeOtp-Algorithm', 'HMAC-SHA-256')
    s.set_custom_property('TimeOtp-Length', '8')
    s.set_custom_property('TimeOtp-Period', '60')

    h = kp.add_entry(shops, 'Hex Shop', 'hex', 'hex-pw')
    h.set_custom_property('TimeOtp-Secret-Hex', '3132333435363738393031323334353637383930', protect=True)

    o = kp.add_entry(root, 'Alter Zugang', 'old', 'old-pw')
    o.set_custom_property('TOTP Seed', 'JBSWY3DPEHPK3PXP', protect=True)
    o.set_custom_property('TOTP Settings', '30;8')

    b = kp.add_entry(root, 'Kaputter Code', 'x', 'y')
    b.set_custom_property('TimeOtp-Secret-Base32', '!!!', protect=True)

    kp.add_entry(root, 'Nur Notiz', '', '', notes='Tresorcode 1234')

    if full:
        bid = kp.add_binary(b'Hallo Anhang\n')
        e.add_attachment(bid, 'hallo.txt')
        bid2 = kp.add_binary(bytes(range(256)) * 4)
        e.add_attachment(bid2, 'daten.bin')
        gone = kp.add_entry(root, 'Geloescht', 'del', 'del-pw')
        kp.trash_entry(gone)


def make(name, kind, cipher='aes256', password='demo', keyfile=None, full=True):
    path = os.path.join(OUT, name)
    kp = create_database(path, password=password, keyfile=keyfile)
    set_kdf(kp, kind)
    kp.kdbx.header.value.dynamic_header.cipher_id.data = cipher
    fill(kp, full)
    kp.save()


os.makedirs(OUT, exist_ok=True)
keyfile_v2(os.path.join(OUT, 'demo.keyx'))
with open(os.path.join(OUT, 'demo.key.bin'), 'wb') as f:
    f.write(b'Beliebige Datei als Schluessel\n' * 3)

make('kdbx4-argon2id.kdbx', 'argon2id')
make('kdbx4-argon2d-chacha.kdbx', 'argon2d', cipher='chacha20', password='demo', keyfile=os.path.join(OUT, 'demo.keyx'), full=False)
make('kdbx4-aes.kdbx', 'aes', full=False)
make('kdbx4-keyonly.kdbx', 'argon2d', password=None, keyfile=os.path.join(OUT, 'demo.key.bin'), full=False)
