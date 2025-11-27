# deb822.py
import ctypes
import json

lib = ctypes.CDLL("./libdeb822.so")
lib.ParseDeb822JSON.argtypes = [ctypes.c_char_p]
lib.ParseDeb822JSON.restype = ctypes.c_char_p


def parse_deb822_file(filename):
    result = lib.ParseDeb822JSON(filename.encode("utf-8"))
    json_str = ctypes.string_at(result).decode("utf-8")
    return json.loads(json_str)


if __name__ == "__main__":
    data = parse_deb822_file("Packages")
    for rec in data:
        print(rec)
