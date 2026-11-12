use Cwd;
my $root = getcwd();
$ENV{'TEXINPUTS'} = "$root/lib//:" . ($ENV{'TEXINPUTS'} // '');
@default_files = ('content/slides.tex');
$out_dir = 'out';
$pdf_mode = 1;
set_tex_cmds('-shell-escape %O %S');
