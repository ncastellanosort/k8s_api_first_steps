import requests
import argparse

parser = argparse.ArgumentParser(
        prog='k8s_bot',
        description='make n get methods on an url'
        )

parser.add_argument('-c', '--count')
parser.add_argument('-u', '--url')

args = parser.parse_args()

for n in range(int(args.count)):
    res = requests.get(args.url)
    print(f'STATUS CODE: {res.status_code}')
    print(f'HEADERS: {res.headers}')
    print(f'RESPONSE: \n{res.text}')
