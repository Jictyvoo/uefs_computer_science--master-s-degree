class Repetir implements Modo {
  public int proximo(int a,
      int t) {
    return (a + 1) % t;
  }
}
void avancar() {
  atual = modo.proximo(
    atual, midias.size());
}
