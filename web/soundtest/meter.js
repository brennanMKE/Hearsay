// Says when the first block of samples arrives from the microphone, and when
// the first one that isn't digital silence does. No samples leave this file.
class Meter extends AudioWorkletProcessor {
  process(inputs) {
    const input = inputs[0][0];
    if (!input) return true;
    if (!this.arrived) {
      this.arrived = true;
      this.port.postMessage("block");
    }
    if (!input.some((sample) => sample !== 0)) return true;
    this.port.postMessage("sound");
    return false;
  }
}
registerProcessor("meter", Meter);
