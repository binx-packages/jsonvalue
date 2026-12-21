# Writes orders.json: 400 orders for Montreal-area cafés (made-up data),
# the input of jsonvalue_bench.bx and bench/go. Run: python3 make_input.py
import json, random
random.seed(7)
cities = ["Montréal", "Laval", "Longueuil", "Québec", "Gatineau", "Sherbrooke", "Trois-Rivières", "Lévis"]
items = ["latte", "croissant", "bagel", "café filtre", "chocolatine", "muffin aux bleuets"]
orders = []
for i in range(400):
    lines = [{"item": random.choice(items), "qty": random.randint(1, 4), "cents": random.randint(250, 900)} for _ in range(random.randint(1, 5))]
    sub = sum(l["qty"] * l["cents"] for l in lines)
    orders.append({
        "id": 10000 + i,
        "city": random.choice(cities),
        "zone": "America/Montreal",
        "paid": random.random() < 0.8,
        "note": None if random.random() < 0.7 else "Livrer à la porte \"arrière\"",
        "placed": "2026-12-%02dT%02d:%02d:00-05:00" % (random.randint(1, 20), random.randint(7, 18), random.randint(0, 59)),
        "lines": lines,
        "subtotal": sub,
        "gst": round(sub * 0.05) / 100,
        "qst": round(sub * 0.09975) / 100,
    })
open("orders.json", "w").write(json.dumps({"orders": orders}, ensure_ascii=False, indent=1))
