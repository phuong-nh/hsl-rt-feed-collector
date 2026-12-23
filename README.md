# HSL Real-time Feed Collector

This repository consumes the HSL MQTT feed for real-time vehicle positions and status.

## Initial Plan

Build a simple Go client that acts as an MQTT subscriber. Incoming data will be buffered locally in a structured folder hierarchy. Because the target cluster has limited resources, files will be packed and transferred to a dedicated storage service for later usage.
