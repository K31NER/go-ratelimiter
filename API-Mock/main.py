from fastapi import FastAPI

app = FastAPI(title="Mock API")

@app.get("/users")
async def read_all_user():
    return {
        "1":"Andres",
        "2":"Camilo",
        "3":"Maria",
        "4": "Keiner"
    }