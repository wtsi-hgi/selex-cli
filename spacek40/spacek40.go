package spacek40

import (
	"path/filepath"
	"selex-cli/batch"
	"strconv"
	"strings"
)

type Spacek40 struct {
	sigFile string
	bakFile string

	mono   bool
	f      bool
	nocall bool
	rna    bool
	dinuc  bool
	logo   bool
	path   bool
	noName bool
	kmer   bool

	lim          string
	lengthCutoff *float64
	iupacCutoff  *float64
	seed         string
	output       string

	randomLength   *int
	minSeedLength  *int
	maxSeedLength  *int
	kmerStart      *int
	kmerEnd        *int
	localMaxCutoff *int
	cutoff         *int
	multiNomial    *int

	commandType CommandType
	identifier  string
	outputDir   string
}

type CommandType int

const (
	Base = iota
	Logo
)

func NewEmpty(identifier, outputDir string) (*Spacek40, error) {
	return &Spacek40{
		identifier: identifier,
		outputDir:  outputDir,
	}, nil
}

func NewBase(b batch.BInfo, cutoff int, identifier, outputDir string) (*Spacek40, error) {

	var sigFile, bakFile string
	switch {
	case b.Unique:
		sigFile = b.SigUniquePath()
		bakFile = b.BakUniquePath()
	case !b.Unique:
		sigFile = b.SigPath()
		bakFile = b.BakPath()
	}

	sk40 := &Spacek40{
		f:           true,
		dinuc:       true,
		nocall:      true,
		multiNomial: &b.Mul,
		cutoff:      &cutoff,
		sigFile:     sigFile,
		bakFile:     bakFile,
		seed:        b.Seed,
		commandType: Base,
		identifier:  identifier,
		outputDir:   outputDir,
	}

	kLen, err := b.KmerSize()
	if err != nil {
		return nil, err
	}
	sk40.setRandomLength(kLen)

	return sk40, nil
}

func (s *Spacek40) OutputFiles() []string {
	var out []string

	fName := filepath.Base(s.sigFile)
	extPos := strings.LastIndexByte(fName, '.')

	basename := fName[:extPos]
	basePath := filepath.Join(filepath.Dir(s.sigFile), basename)
	switch s.commandType {
	case Base:
		out = append(out, basePath+".seq_ADM_background_corrected_riverlake_logo.svg")
		out = append(out, basePath+".seq_ADM_logo.svg")
		out = append(out, basePath+".seq_ADM_riverlake_logo.svg")
		out = append(out, basePath+".seq_logo.svg")
		out = append(out, filepath.Join(s.outputDir, s.identifier+"_short.pfm.png"))
		out = append(out, filepath.Join(s.outputDir, s.identifier+"_short.pfm"))
	}
	return out
}

func (s *Spacek40) Command() string {
	args := []string{"spacek40"}
	args = append(args, s.args()...)
	return strings.TrimSpace(strings.Join(args, " ") + " | tee " + s.stdoutFile())
}

func (s *Spacek40) PfmCommand() string {
	return "grep One.Hit......[ACGTU] " + s.stdoutFile() + " | tee " + s.pfmFile()
}

func (s *Spacek40) TrimPfmCommand() string {
	return strings.Join([]string{
		"selex-cli",
		"trimPfm",
		"--pfm-path",
		s.pfmFile(),
		"--short-pfm-path",
		s.shortPfmFile(),
		"--seed",
		s.seed,
	}, " ")
}

func (s *Spacek40) ShortPfmCommand() string {
	return "spacek40 --logo -path -noname -nocall " + s.shortPfmFile()
}

func (s *Spacek40) stdoutFile() string {
	return filepath.Join(s.outputDir, s.identifier+".spacek40output")
}

func (s *Spacek40) pfmFile() string {
	return filepath.Join(s.outputDir, s.identifier+".pfm")
}

func (s *Spacek40) shortPfmFile() string {
	return filepath.Join(s.outputDir, s.identifier+"_short.pfm")
}

func (s *Spacek40) args() []string {
	args := []string{}

	if s.mono {
		args = append(args, "-mono")
	}
	if s.f {
		args = append(args, "--f")
	}
	if s.dinuc {
		args = append(args, "-dinuc")
	}
	if s.nocall {
		args = append(args, "-nocall")
	}
	if s.multiNomial != nil {
		multinomial := strconv.Itoa(*s.multiNomial)
		args = append(args, "-m="+multinomial)
	}
	if s.logo {
		args = append(args, "--logo")
	}
	if s.path {
		args = append(args, "-path")
	}
	if s.noName {
		args = append(args, "-noname")
	}
	if s.kmer {
		args = append(args, "-kmer")
	}
	if s.rna {
		args = append(args, "-rna")
	}
	if s.lim != "" {
		args = append(args, "-lim="+s.lim)
	}
	if s.randomLength != nil {
		args = append(args, "-"+strconv.Itoa(*s.randomLength)+"N")
	}
	if s.output != "" {
		args = append(args, "-o="+s.output)
	}
	if s.bakFile != "" {
		args = append(args, s.bakFile)
	}
	if s.sigFile != "" {
		args = append(args, s.sigFile)
	}
	if s.iupacCutoff != nil {
		iCutoff := strconv.FormatFloat(*s.iupacCutoff, 'f', -1, 64)
		args = append(args, "-iupca="+iCutoff)
	}
	if s.seed != "" {
		args = append(args, s.seed)
	}
	if s.maxSeedLength != nil {
		maxSeedLen := strconv.Itoa(*s.maxSeedLength)
		args = append(args, maxSeedLen)
	}
	if s.minSeedLength != nil {
		minSeedLen := strconv.Itoa(*s.minSeedLength)
		args = append(args, minSeedLen)
	}

	if s.lengthCutoff != nil {
		lCutoff := strconv.FormatFloat(*s.lengthCutoff, 'f', -1, 64)
		args = append(args, "--longer="+lCutoff)
	}
	if s.kmerStart != nil && s.kmerEnd != nil {
		ks := strconv.Itoa(*s.kmerStart)
		ke := strconv.Itoa(*s.kmerEnd)
		args = append(args, ks, ke)
	}
	if s.localMaxCutoff != nil {
		args = append(args, strconv.Itoa(*s.localMaxCutoff))
	}
	if s.cutoff != nil {
		args = append(args, strconv.Itoa(*s.cutoff))
	}

	return args
}

func (s *Spacek40) setOutputDir(dir string) {
	s.outputDir = dir
}

func (s *Spacek40) setIdentifier(identifier string) {
	s.identifier = identifier
}

func (s *Spacek40) toggleMono() {
	s.mono = !s.mono
}

func (s *Spacek40) toggleF() {
	s.f = !s.f
}

func (s *Spacek40) toggleNocall() {
	s.nocall = !s.nocall
}

func (s *Spacek40) toggleRna() {
	s.rna = !s.rna
}

func (s *Spacek40) setRandomLength(i int) {
	s.randomLength = &i
}

func (s *Spacek40) setLim(s2 string) {
	s.lim = s2
}

func (s *Spacek40) setLengthCutoff(f float64) {
	s.lengthCutoff = &f
}

func (s *Spacek40) setIupcaCutoff(f float64) {
	s.iupacCutoff = &f
}

func (s *Spacek40) setMinSeedLength(i int) {
	s.minSeedLength = &i
}

func (s *Spacek40) setMaxSeedLength(i int) {
	s.maxSeedLength = &i
}

func (s *Spacek40) setLocalMaxCutoff(i int) {
	s.localMaxCutoff = &i
}

func (s *Spacek40) setSeed(s2 string) {
	s.seed = s2
}

func (s *Spacek40) setKmerRange(i int, i2 int) {
	s.kmerStart = &i
	s.kmerEnd = &i2
}

func (s *Spacek40) setSigFile(sigFile string) {
	s.sigFile = sigFile
}

func (s *Spacek40) setBakFile(bakfile string) {
	s.bakFile = bakfile
}

func (s *Spacek40) setCutoff(i int) {
	s.cutoff = &i
}

func (s *Spacek40) setOutput(path string) {
	s.output = path
}

func (s *Spacek40) toggleDinuc() {
	s.dinuc = !s.dinuc
}

func (s *Spacek40) setMultiNomial(i int) {
	s.multiNomial = &i
}

func (s *Spacek40) toggleNoName() {
	s.noName = !s.noName
}

func (s *Spacek40) toggleKmer() {
	s.kmer = !s.kmer
}

func (s *Spacek40) togglePath() {
	s.path = !s.path
}

func (s *Spacek40) toggleLogo() {
	s.logo = !s.logo
}
