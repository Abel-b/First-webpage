import express from "express";
const app = express();
app.get("/health", (_req, res) => res.type("text/plain").send("railpack healthy"));
app.use(express.static("dist"));
app.listen(Number(process.env.PORT || 8080), "0.0.0.0");
