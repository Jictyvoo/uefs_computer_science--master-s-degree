void avancar(String modo) {
  if (modo.equals("repetir"))
    atual = (atual + 1) % midias.size();
  else if (atual < midias.size() - 1)
    atual++;
  Midia m = midias.get(atual);
  if (m instanceof Episodio)
    out.println("Ep. " + m.titulo());
  else out.println(m.titulo());
}
