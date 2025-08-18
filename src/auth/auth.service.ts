import {
  ConflictException,
  Injectable,
  UnauthorizedException,
} from '@nestjs/common';
import { PrismaService } from 'src/prisma/prisma.service';
import { SignUpDTO } from './dto/sign-up.dto';
import * as argon2 from 'argon2';
import { NodemailerService } from 'src/nodemailer/nodemailer.service';
import { ConfigService } from '@nestjs/config';
import { SignInDTO } from './dto/sign-in.dto';
import { JwtService } from '@nestjs/jwt';

@Injectable()
export class AuthService {
  constructor(
    private readonly prisma: PrismaService,
    private readonly mail: NodemailerService,
    private readonly config: ConfigService,
    private readonly jwt: JwtService,
  ) {}

  async signIn(dto: SignInDTO) {
    const user = await this.prisma.user.findUnique({
      where: {
        email: dto.email,
      },
    });

    if (!user) {
      throw new UnauthorizedException('Invalid email and/or password');
    }

    const match = argon2.verify(user.password, dto.password);
    if (!match) {
      throw new UnauthorizedException('Invalid email and/or password');
    }

    const jwt = await this.jwt.signAsync(
      { id: user.id },
      { secret: this.config.get('JWT_SECRET') },
    );

    return {
      data: {
        user: { id: user.id, email: user.email, name: user.name },
        jwt,
      },
    };
  }

  // TODO: Add Email Verification
  async signUp(dto: SignUpDTO) {
    const userWithEmailExistsQuery = this.prisma.user.findUnique({
      where: {
        email: dto.email,
      },
    });

    const userWithNameExistsQuery = this.prisma.user.findUnique({
      where: {
        name: dto.name,
      },
    });

    const [userWithEmailExists, userWithNameExists] = await Promise.all([
      userWithEmailExistsQuery,
      userWithNameExistsQuery,
    ]);

    if (userWithEmailExists) {
      throw new ConflictException('User with such email already exists');
    }

    if (userWithNameExists) {
      throw new ConflictException('User with such name already exists');
    }

    const hash = await argon2.hash(dto.password, { type: argon2.argon2id });

    const user = await this.prisma.user.create({
      data: {
        name: dto.name,
        email: dto.email,
        password: hash,
      },
      select: {
        name: true,
        email: true,
      },
    });

    return {
      data: user,
    };
  }
}
