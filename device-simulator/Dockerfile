FROM python:3.12-slim
WORKDIR /app
COPY device-simulator/requirements.txt /tmp/requirements.txt
RUN pip install --no-cache-dir -r /tmp/requirements.txt
COPY device-simulator device-simulator
CMD ["python", "device-simulator/simulate_devices.py", "--mode", "all"]

