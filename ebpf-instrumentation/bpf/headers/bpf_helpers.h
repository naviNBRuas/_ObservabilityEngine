#ifndef __BPF_HELPERS_H
#define __BPF_HELPERS_H

/* helper macro to place programs, maps, license in
 * different sections in elf_bpf file. Section names
 * are interpreted by elf_bpf loader
 */
#define SEC(NAME) __attribute__((section(NAME), used))

/* Helper macro to print out debug messages */
#define bpf_printk(fmt, ...)				\
({                            				\
	char ____fmt[] = fmt;               			\
	bpf_trace_printk(____fmt, sizeof(____fmt),	\
				 ##__VA_ARGS__);       			\
})

/* Definition of functionality in other modules */

static void *(*bpf_map_lookup_elem)(void *map, void *key) =
	(void *) 1;
static int (*bpf_map_update_elem)(void *map, void *key, void *value,
				  unsigned long long flags) = (void *) 2;
static int (*bpf_map_delete_elem)(void *map, void *key) =
	(void *) 3;
static int (*bpf_probe_read)(void *dst, int size, void *unsafe_ptr) =
	(void *) 4;
static unsigned long long (*bpf_ktime_get_ns)(void) =
	(void *) 5;
static int (*bpf_trace_printk)(const char *fmt, int fmt_size, ...) =
	(void *) 6;
static unsigned long long (*bpf_get_current_pid_tgid)(void) =
	(void *) 14;
static int (*bpf_get_current_comm)(void *buf, int buf_size) =
	(void *) 16;
static unsigned long long (*bpf_get_current_uid_gid)(void) =
	(void *) 15;
static int (*bpf_perf_event_output)(void *ctx, void *map,
				    unsigned long long flags, void *data,
				    int size) = (void *) 25;
static int (*bpf_probe_read_str)(void *dst, int size,
				 const void *unsafe_ptr) = (void *) 45;

/* llvm builtin functions that eBPF C program may use to
 * emit BPF_LD_ABS and BPF_LD_IND instructions
 */
unsigned long long load_byte(void *skb,
			     unsigned long long off) asm("llvm.bpf.load.byte");
unsigned long long load_half(void *skb,
			     unsigned long long off) asm("llvm.bpf.load.half");
unsigned long long load_word(void *skb,
			     unsigned long long off) asm("llvm.bpf.load.word");

#endif
