from flask import Flask
app = Flask(__name__)
@app.get('/')
def index():
    return 'SemayCloud Flask server'
@app.get('/health')
def health():
    return 'python healthy'