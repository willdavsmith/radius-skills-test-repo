const express = require('express');
const http = require('http');
const path = require('path');

const app = express();
const PORT = process.env.PORT || 3000;

// Parse backend connection from Radius env vars
function getConnProp(connName, prop, fallback) {
  const direct = process.env[`CONNECTION_${connName}_${prop}`];
  if (direct) return direct;
  const propsJSON = process.env[`CONNECTION_${connName}_PROPERTIES`];
  if (propsJSON) {
    try {
      const props = JSON.parse(propsJSON);
      const key = prop.charAt(0).toLowerCase() + prop.slice(1);
      if (props[key] !== undefined) return String(props[key]);
    } catch {}
  }
  return fallback;
}

const BACKEND_HOST = getConnProp('BACKEND', 'HOST', 'localhost');
const BACKEND_PORT = getConnProp('BACKEND', 'PORT', '8080');
const BACKEND_URL = `http://${BACKEND_HOST}:${BACKEND_PORT}`;

app.use(express.static(path.join(__dirname, 'public')));

// Proxy API requests to the Go backend
app.use('/api', (req, res) => {
  const options = {
    hostname: BACKEND_HOST,
    port: BACKEND_PORT,
    path: req.originalUrl,
    method: req.method,
    headers: { 'Content-Type': 'application/json' },
  };

  const proxyReq = http.request(options, (proxyRes) => {
    res.writeHead(proxyRes.statusCode, proxyRes.headers);
    proxyRes.pipe(res);
  });

  proxyReq.on('error', (err) => {
    console.error('Backend proxy error:', err.message);
    res.status(502).json({ error: 'Backend unavailable' });
  });

  req.pipe(proxyReq);
});

app.get('/healthz', (req, res) => res.send('ok'));
app.get('/readyz', (req, res) => res.send('ok'));

app.listen(PORT, () => {
  console.log(`Frontend listening on :${PORT}`);
  console.log(`Proxying API to ${BACKEND_URL}`);
});
