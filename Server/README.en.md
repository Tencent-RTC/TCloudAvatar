[简体中文](./README.md) | English

# AvatarKit Server SDK Documentation

This directory is the documentation entry point for the Real-Time Avatar Server SDK for **backend developers**. The SDK is available for Go and Node.js (TypeScript) in two editions:

| Edition        | Directory                    | Division of responsibilities                                                                                                                                                                                                   |
| -------------- | ---------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| **End-to-End** | [end-to-end/](./end-to-end/) | Includes the LLM conversation, speech synthesis, avatar rendering, and stream publishing; your backend only creates sessions and sends text and control commands                                                               |
| **Rendering**  | [rendering/](./rendering/)   | For backends that already have ASR / LLM / TTS capabilities: your backend handles the conversation and speech synthesis, sends upstream audio to the SDK, and the rendering service drives the avatar and publishes the stream |

